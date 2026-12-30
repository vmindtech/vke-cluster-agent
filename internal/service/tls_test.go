package service

import (
	"crypto/tls"
	"encoding/pem"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vmindtech/vke-cluster-agent/internal/dto/request"
)

// newTestServer answers like Keystone and the VKE API and counts the requests it receives.
func newTestServer(t *testing.T) (server *httptest.Server, caCertPEM string, requests *atomic.Int32) {
	t.Helper()

	requests = &atomic.Int32{}
	server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/auth/tokens") {
			w.Header().Set("X-Subject-Token", "test-token")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"token":{"expires_at":"2099-01-01T00:00:00.000000Z","catalog":[]}}`)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)

	caCertPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
	return server, caCertPEM, requests
}

func serviceCalls(tlsConfig *tls.Config, url string) map[string]func() error {
	vke := NewVKEService(tlsConfig)
	openstack := NewOpenstackService(tlsConfig)

	return map[string]func() error{
		"ValidateAndCreateSession": func() error {
			_, err := openstack.ValidateAndCreateSession("project", "id", "secret", url+"/v3/")
			return err
		},
		"GetCluster": func() error {
			_, err := vke.GetCluster("cluster", "token", url)
			return err
		},
		"UpdateKubeconfig": func() error {
			return vke.UpdateKubeconfig("cluster", "token", url, "kubeconfig")
		},
		"UpdateCluster": func() error {
			return vke.UpdateCluster("cluster", "token", url, request.UpdateClusterRequest{})
		},
	}
}

func TestUntrustedCertificateIsRejected(t *testing.T) {
	server, _, requests := newTestServer(t)

	tlsConfig, err := NewTLSConfig("")
	if err != nil {
		t.Fatal(err)
	}

	for name, call := range serviceCalls(tlsConfig, server.URL) {
		t.Run(name, func(t *testing.T) {
			requests.Store(0)
			err := call()
			if err == nil || !strings.Contains(err.Error(), "certificate") {
				t.Fatalf("expected a certificate error, got: %v", err)
			}
			if n := requests.Load(); n != 0 {
				t.Fatalf("server received %d request(s), expected none", n)
			}
		})
	}
}

func TestConfiguredCAIsTrusted(t *testing.T) {
	server, caCertPEM, requests := newTestServer(t)

	tlsConfig, err := NewTLSConfig(caCertPEM)
	if err != nil {
		t.Fatal(err)
	}

	for name, call := range serviceCalls(tlsConfig, server.URL) {
		t.Run(name, func(t *testing.T) {
			requests.Store(0)
			if err := call(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if requests.Load() == 0 {
				t.Fatal("server received no request")
			}
		})
	}
}

func TestInvalidCACertIsRejected(t *testing.T) {
	if _, err := NewTLSConfig("not a certificate"); err == nil {
		t.Fatal("expected an error for an invalid CA certificate")
	}
}
