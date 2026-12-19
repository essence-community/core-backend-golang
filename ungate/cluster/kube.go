package cluster

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

type kubePod struct {
	Metadata struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	} `json:"metadata"`
	Status struct {
		PodIP string `json:"podIP"`
	} `json:"status"`
}

type kubeList struct {
	Items []kubePod `json:"items"`
}

type kubeOpts struct {
	Host      string
	Port      string
	Namespace string
	Labels    string
	TokenFile string
	CAFile    string
	Protocol  string
	Version   string
	Interval  time.Duration
	Client    *http.Client
}

// PollInterval — период опроса pod. Пустой интервал даёт 5000 мс.
func PollInterval() time.Duration {
	raw := strings.TrimSpace(os.Getenv("KUBERNETES_OPERATION_SLEEP"))
	if raw == "" {
		return 5 * time.Second
	}
	ms, err := strconv.Atoi(raw)
	if err != nil || ms <= 0 {
		return 5 * time.Second
	}
	return time.Duration(ms) * time.Millisecond
}

func kubeFromEnv() kubeOpts {
	ns := os.Getenv("KUBERNETES_NAMESPACE")
	if ns == "" {
		ns = os.Getenv("OPENSHIFT_KUBE_PING_NAMESPACE")
	}
	if ns == "" {
		ns = "default"
	}
	labels := os.Getenv("KUBERNETES_LABELS")
	if labels == "" {
		labels = os.Getenv("OPENSHIFT_KUBE_PING_LABELS")
	}
	token := os.Getenv("SA_TOKEN_FILE")
	if token == "" {
		token = "/var/run/secrets/kubernetes.io/serviceaccount/token"
	}
	ca := os.Getenv("KUBERNETES_CA_CERTIFICATE_FILE")
	if ca == "" {
		ca = "/var/run/secrets/kubernetes.io/serviceaccount/ca.crt"
	}
	proto := os.Getenv("KUBERNETES_MASTER_PROTOCOL")
	if proto == "" {
		proto = "https"
	}
	ver := os.Getenv("KUBERNETES_API_VERSION")
	if ver == "" {
		ver = "v1"
	}
	return kubeOpts{
		Host:      os.Getenv("KUBERNETES_SERVICE_HOST"),
		Port:      os.Getenv("KUBERNETES_SERVICE_PORT"),
		Namespace: ns,
		Labels:    labels,
		TokenFile: token,
		CAFile:    ca,
		Protocol:  proto,
		Version:   ver,
		Interval:  PollInterval(),
	}
}

func (n *Node) watchKube(ctx context.Context) {
	opts := kubeFromEnv()
	if opts.Host == "" || opts.Port == "" {
		return
	}
	n.runKube(ctx, opts)
}

func (n *Node) runKube(ctx context.Context, opts kubeOpts) {
	if opts.Interval <= 0 {
		opts.Interval = PollInterval()
	}
	client := opts.Client
	if client == nil {
		client = kubeClient(opts)
	}
	token := ""
	if raw, err := os.ReadFile(opts.TokenFile); err == nil {
		token = strings.TrimSpace(string(raw))
	}
	labels := opts.Labels
	for {
		if ctx.Err() != nil {
			return
		}
		pod, status, err := kubeGetPod(ctx, client, opts, token, n.cfg.Node)
		if err != nil {
			zap.L().Error("kube own pod", zap.Error(err))
			if !sleepCtx(ctx, opts.Interval) {
				return
			}
			continue
		}
		if status >= 400 && status < 500 {
			break
		}
		if status >= 200 && status < 300 {
			n.Upsert(Server{Name: n.cfg.Node, Addr: pod.Status.PodIP, Port: n.cfg.Port})
			if labels == "" {
				labels = joinLabels(pod.Metadata.Labels)
			}
		}
		break
	}
	if labels == "" {
		return
	}
	for {
		if ctx.Err() != nil {
			return
		}
		list, status, err := kubeListPods(ctx, client, opts, token, labels)
		if err != nil {
			zap.L().Error("kube pods", zap.Error(err))
		} else if status >= 400 && status < 500 {
			return
		} else if status >= 200 && status < 300 && len(list) > 0 {
			servers := make([]Server, 0, len(list))
			for _, pod := range list {
				servers = append(servers, Server{Name: pod.Metadata.Name, Addr: pod.Status.PodIP, Port: n.cfg.Port})
			}
			n.Replace(servers)
		}
		if !sleepCtx(ctx, opts.Interval) {
			return
		}
	}
}

func kubeClient(opts kubeOpts) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if opts.Protocol == "https" {
		cfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if raw, err := os.ReadFile(opts.CAFile); err == nil {
			pool := x509.NewCertPool()
			if pool.AppendCertsFromPEM(raw) {
				cfg.RootCAs = pool
			}
		}
		transport.TLSClientConfig = cfg
	}
	return &http.Client{Timeout: 30 * time.Second, Transport: transport}
}

func kubeURL(opts kubeOpts, path string) string {
	return fmt.Sprintf("%s://%s:%s/api/%s/namespaces/%s/%s", opts.Protocol, opts.Host, opts.Port, opts.Version, opts.Namespace, path)
}

func kubeGetPod(ctx context.Context, client *http.Client, opts kubeOpts, token, name string) (kubePod, int, error) {
	var pod kubePod
	status, raw, err := kubeDo(ctx, client, kubeURL(opts, "pods/"+url.PathEscape(name)), token)
	if err != nil {
		return pod, status, err
	}
	if status >= 200 && status < 300 {
		err = json.Unmarshal(raw, &pod)
	}
	return pod, status, err
}

func kubeListPods(ctx context.Context, client *http.Client, opts kubeOpts, token, labels string) ([]kubePod, int, error) {
	query := url.Values{}
	query.Set("labelSelector", labels)
	status, raw, err := kubeDo(ctx, client, kubeURL(opts, "pods")+"?"+query.Encode(), token)
	if err != nil {
		return nil, status, err
	}
	if status < 200 || status >= 300 {
		return nil, status, nil
	}
	var list kubeList
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, status, err
	}
	return list.Items, status, nil
}

func kubeDo(ctx context.Context, client *http.Client, rawURL, token string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

func joinLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	parts := make([]string, 0, len(labels))
	for key, value := range labels {
		parts = append(parts, key+"="+value)
	}
	return strings.Join(parts, ",")
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
