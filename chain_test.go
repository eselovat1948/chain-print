package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNormalizeHost(t *testing.T) {
	cases := []struct {
		name    string
		target  string
		port    string
		want    string
		wantErr bool
	}{
		{"bare host", "example.org", "443", "example.org:443", false},
		{"explicit port", "example.org:8443", "443", "example.org:8443", false},
		{"surrounding space", "  example.org  ", "443", "example.org:443", false},
		{"custom default port", "example.org", "8443", "example.org:8443", false},
		{"scheme rejected", "https://example.org", "443", "", true},
		{"blank rejected", "   ", "443", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeHost(tc.target, tc.port)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func sampleChain(now time.Time) Chain {
	return Chain{
		Host:    "example.org:443",
		Fetched: now,
		Links: []Link{
			{Index: 0, Subject: "CN=example.org", Issuer: "CN=R11", NotBefore: now.Add(-48 * time.Hour), NotAfter: now.Add(60 * 24 * time.Hour)},
			{Index: 1, Subject: "CN=R11", Issuer: "CN=ISRG Root X1", NotBefore: now.Add(-96 * time.Hour), NotAfter: now.Add(2 * time.Hour), IsCA: true},
			{Index: 2, Subject: "CN=ISRG Root X1", Issuer: "CN=ISRG Root X1", NotBefore: now.Add(-240 * time.Hour), NotAfter: now.Add(-time.Hour), IsCA: true},
		},
	}
}

func TestClassify(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		link Link
		warn int
		want Status
	}{
		{"healthy link", Link{NotAfter: now.Add(90 * 24 * time.Hour)}, 14, StatusValid},
		{"inside warn window", Link{NotAfter: now.Add(5 * 24 * time.Hour)}, 14, StatusExpiring},
		{"already expired", Link{NotAfter: now.Add(-time.Hour)}, 14, StatusExpired},
		{"expiry exactly now", Link{NotAfter: now}, 14, StatusExpired},
		{"zero warn window", Link{NotAfter: now.Add(time.Hour)}, 0, StatusValid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.link, now, tc.warn); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestFormatChain(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	if err := FormatChain(&buf, sampleChain(now), now, 14); err != nil {
		t.Fatalf("FormatChain returned %v", err)
	}
	out := buf.String()
	for _, want := range []string{"IDX", "example.org", "valid", "expiring", "expired"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWorst(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	if got := Worst(sampleChain(now), now, 14); got != StatusExpired {
		t.Fatalf("got %s, want %s", got, StatusExpired)
	}
	healthy := Chain{Links: []Link{{NotAfter: now.Add(400 * 24 * time.Hour)}}}
	if got := Worst(healthy, now, 14); got != StatusValid {
		t.Fatalf("got %s, want %s", got, StatusValid)
	}
}
