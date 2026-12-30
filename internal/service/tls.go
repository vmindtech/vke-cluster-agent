package service

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
)

// NewTLSConfig returns the TLS settings for connections to Keystone and the VKE API.
// Server certificates are verified against the system CA pool. caCertPEM is optional
// and adds one or more PEM encoded CA certificates to that pool.
func NewTLSConfig(caCertPEM string) (*tls.Config, error) {
	if caCertPEM == "" {
		return &tls.Config{}, nil
	}

	pool, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("failed to load system CA pool: %w", err)
	}
	if !pool.AppendCertsFromPEM([]byte(caCertPEM)) {
		return nil, fmt.Errorf("no valid PEM certificate found in VKE_CA_CERT")
	}

	return &tls.Config{RootCAs: pool}, nil
}
