package share

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHTTPSAgentSkipVerify(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	plain := &http.Client{Timeout: time.Second}
	if _, err := plain.Get(srv.URL); err == nil {
		t.Fatal("expected verify error")
	}

	client := &http.Client{Timeout: time.Second}
	if err := ApplyHTTPSAgent(client, `{"rejectUnauthorized":false}`); err != nil {
		t.Fatal(err)
	}
	res, err := client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
}

func TestHTTPSAgentCAFileAndPEM(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	dir := t.TempDir()
	path := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, ca := range []string{path, string(pemBytes)} {
		raw, _ := json.Marshal(map[string]any{"ca": ca})
		client := &http.Client{Timeout: time.Second}
		if err := ApplyHTTPSAgent(client, string(raw)); err != nil {
			t.Fatal(err)
		}
		res, err := client.Get(srv.URL)
		if err != nil {
			t.Fatalf("ca %s: %v", ca[:12], err)
		}
		res.Body.Close()
	}
}

func TestHTTPSAgentClientCert(t *testing.T) {
	certPEM, keyPEM := mustCert(t)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.TLS.PeerCertificates) == 0 {
			t.Error("no client cert")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	srv.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert}
	srv.StartTLS()
	defer srv.Close()

	dir := t.TempDir()
	certPath := filepath.Join(dir, "client.pem")
	keyPath := filepath.Join(dir, "client.key")
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{string(certPEM), string(keyPEM)}, {certPath, keyPath}} {
		raw, _ := json.Marshal(map[string]any{
			"rejectUnauthorized": false,
			"cert":               pair[0],
			"key":                pair[1],
		})
		client := &http.Client{Timeout: time.Second}
		if err := ApplyHTTPSAgent(client, string(raw)); err != nil {
			t.Fatal(err)
		}
		res, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
}

func TestHTTPSAgentErrors(t *testing.T) {
	if _, err := TLSFromHTTPSAgent("{"); err == nil {
		t.Fatal("bad json")
	}
	if _, err := TLSFromHTTPSAgent(`{"ca":"/no/such/ca.pem"}`); err == nil {
		t.Fatal("missing ca")
	}
	if _, err := TLSFromHTTPSAgent(`{"cert":"x"}`); err == nil {
		t.Fatal("cert without key")
	}
	cfg, err := TLSFromHTTPSAgent("")
	if err != nil || cfg != nil {
		t.Fatalf("empty %v %v", cfg, err)
	}
}

func mustCert(t *testing.T) ([]byte, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "client"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
}
