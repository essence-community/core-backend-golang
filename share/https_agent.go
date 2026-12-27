package share

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// httpsAgentJSON — настройки TLS исходящего HTTPS, как у Node https.Agent.
type httpsAgentJSON struct {
	RejectUnauthorized *bool           `json:"rejectUnauthorized"`
	CA                 json.RawMessage `json:"ca"`
	Cert               string          `json:"cert"`
	Key                string          `json:"key"`
	Passphrase         string          `json:"passphrase"`
}

// ApplyHTTPSAgentParam читает httpsAgent из конфига и настраивает TLS клиента.
func ApplyHTTPSAgentParam(client *http.Client, param *Config) error {
	if client == nil || param == nil {
		return nil
	}
	raw, ok := param.GetString("httpsAgent")
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	return ApplyHTTPSAgent(client, raw)
}

// ApplyHTTPSAgent ставит TLS из JSON httpsAgent на транспорт клиента.
// Пустая строка ничего не меняет. ca, cert и key — путь к файлу или сам сертификат либо ключ.
// rejectUnauthorized false отключает проверку сертификата сервера.
func ApplyHTTPSAgent(client *http.Client, raw string) error {
	cfg, err := TLSFromHTTPSAgent(raw)
	if err != nil || cfg == nil {
		return err
	}
	tr, err := clientTransport(client)
	if err != nil {
		return err
	}
	tr.TLSClientConfig = cfg
	client.Transport = tr
	return nil
}

// TLSFromHTTPSAgent разбирает JSON httpsAgent. Пустая строка даёт nil без ошибки.
func TLSFromHTTPSAgent(raw string) (*tls.Config, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var agent httpsAgentJSON
	if err := json.Unmarshal([]byte(raw), &agent); err != nil {
		return nil, fmt.Errorf("httpsAgent: %w", err)
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if agent.RejectUnauthorized != nil && !*agent.RejectUnauthorized {
		cfg.InsecureSkipVerify = true
	}
	if len(agent.CA) > 0 && string(agent.CA) != "null" {
		pool, err := caPool(agent.CA)
		if err != nil {
			return nil, err
		}
		cfg.RootCAs = pool
	}
	if agent.Cert != "" || agent.Key != "" {
		cert, err := clientCert(agent.Cert, agent.Key, agent.Passphrase)
		if err != nil {
			return nil, err
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}

// clientTransport возвращает клон транспорта клиента, не трогая DefaultTransport.
func clientTransport(client *http.Client) (*http.Transport, error) {
	switch t := client.Transport.(type) {
	case nil:
		return http.DefaultTransport.(*http.Transport).Clone(), nil
	case *http.Transport:
		return t.Clone(), nil
	default:
		return nil, fmt.Errorf("httpsAgent: unsupported transport")
	}
}

// caPool собирает пул CA из строки или массива строк.
func caPool(raw json.RawMessage) (*x509.CertPool, error) {
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return appendCA(x509.NewCertPool(), one)
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err != nil {
		return nil, fmt.Errorf("httpsAgent ca: %w", err)
	}
	pool := x509.NewCertPool()
	for _, item := range many {
		var err error
		pool, err = appendCA(pool, item)
		if err != nil {
			return nil, err
		}
	}
	return pool, nil
}

// appendCA добавляет один сертификат CA в пул.
func appendCA(pool *x509.CertPool, raw string) (*x509.CertPool, error) {
	pemBytes, err := agentMaterial(raw)
	if err != nil {
		return nil, err
	}
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("httpsAgent: ca is not a PEM certificate")
	}
	return pool, nil
}

// clientCert читает клиентский сертификат и ключ.
func clientCert(certRaw, keyRaw, passphrase string) (tls.Certificate, error) {
	if certRaw == "" || keyRaw == "" {
		return tls.Certificate{}, fmt.Errorf("httpsAgent: cert and key are required together")
	}
	certPEM, err := agentMaterial(certRaw)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM, err := agentMaterial(keyRaw)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM, err = decryptKey(keyPEM, passphrase)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("httpsAgent: %w", err)
	}
	return cert, nil
}

// agentMaterial читает файл, если путь существует, иначе берёт сам сертификат или ключ.
func agentMaterial(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("httpsAgent: empty certificate")
	}
	if info, err := os.Stat(raw); err == nil && !info.IsDir() {
		b, err := os.ReadFile(raw)
		if err != nil {
			return nil, fmt.Errorf("httpsAgent: %w", err)
		}
		return b, nil
	}
	return []byte(raw), nil
}

// decryptKey снимает пароль с PEM-ключа, если он зашифрован.
func decryptKey(keyPEM []byte, passphrase string) ([]byte, error) {
	var out []byte
	rest := keyPEM
	changed := false
	for {
		block, next := pem.Decode(rest)
		if block == nil {
			break
		}
		rest = next
		if !x509.IsEncryptedPEMBlock(block) {
			out = append(out, pem.EncodeToMemory(block)...)
			continue
		}
		if passphrase == "" {
			return nil, fmt.Errorf("httpsAgent: key is encrypted")
		}
		plain, err := x509.DecryptPEMBlock(block, []byte(passphrase))
		if err != nil {
			return nil, fmt.Errorf("httpsAgent: %w", err)
		}
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: block.Type, Bytes: plain})...)
		changed = true
	}
	if !changed && len(out) == 0 {
		return keyPEM, nil
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("httpsAgent: key is not PEM")
	}
	return out, nil
}
