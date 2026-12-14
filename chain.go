package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// Link is one certificate in the chain as presented by the peer.
type Link struct {
	Index     int       `json:"index"`
	Subject   string    `json:"subject"`
	Issuer    string    `json:"issuer"`
	NotBefore time.Time `json:"not_before"`
	NotAfter  time.Time `json:"not_after"`
	DNSNames  []string  `json:"dns_names,omitempty"`
	IsCA      bool      `json:"is_ca"`
}

// Chain is the result of a single handshake.
type Chain struct {
	Host    string    `json:"host"`
	Fetched time.Time `json:"fetched"`
	Links   []Link    `json:"links"`
}

// ErrEmptyTarget is returned when no host was supplied.
var ErrEmptyTarget = errors.New("empty target")

// NormalizeHost appends the default port when the target omits one.
func NormalizeHost(target, port string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", ErrEmptyTarget
	}
	if strings.Contains(target, "://") {
		return "", fmt.Errorf("target %q must not include a scheme", target)
	}
	if _, _, err := net.SplitHostPort(target); err == nil {
		return target, nil
	}
	if strings.Contains(target, ":") && !strings.HasPrefix(target, "[") {
		return "", fmt.Errorf("target %q looks malformed", target)
	}
	return net.JoinHostPort(target, port), nil
}

// HostOnly strips the port from a normalized target.
func HostOnly(target string) string {
	host, _, err := net.SplitHostPort(target)
	if err != nil {
		return target
	}
	return host
}

// Fetch dials target and records the chain the peer presents.
func Fetch(target string, timeout time.Duration) (Chain, error) {
	addr, err := NormalizeHost(target, "443")
	if err != nil {
		return Chain{}, err
	}
	dialer := &net.Dialer{Timeout: timeout}
	cfg := &tls.Config{
		ServerName: HostOnly(addr),
		MinVersion: tls.VersionTLS12,
	}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, cfg)
	if err != nil {
		return Chain{}, fmt.Errorf("handshake with %s: %w", addr, err)
	}
	defer conn.Close()

	state := conn.ConnectionState()
	links := make([]Link, 0, len(state.PeerCertificates))
	for i, cert := range state.PeerCertificates {
		links = append(links, linkFromCert(i, cert))
	}
	return Chain{Host: addr, Fetched: time.Now().UTC(), Links: links}, nil
}

func linkFromCert(index int, cert *x509.Certificate) Link {
	return Link{
		Index:     index,
		Subject:   cert.Subject.String(),
		Issuer:    cert.Issuer.String(),
		NotBefore: cert.NotBefore.UTC(),
		NotAfter:  cert.NotAfter.UTC(),
		DNSNames:  append([]string(nil), cert.DNSNames...),
		IsCA:      cert.IsCA,
	}
}
