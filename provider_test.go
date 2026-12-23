package showprovider

import (
	"errors"
	"testing"
)

type stubResolver struct {
	ip  string
	err error
}

func (s stubResolver) ExternalIP() (string, error) { return s.ip, s.err }

func TestDetectProvider_known(t *testing.T) {
	// 14.128.128.1 is in cafe24 range (14.128.128.0/17)
	info, err := detectProvider(stubResolver{ip: "14.128.128.1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ProviderSlug != "cafe24" {
		t.Errorf("want slug cafe24, got %q", info.ProviderSlug)
	}
	if info.Group != "Cloud/IDC" {
		t.Errorf("want group Cloud/IDC, got %q", info.Group)
	}
	if info.ExternalIP != "14.128.128.1" {
		t.Errorf("want ExternalIP 14.128.128.1, got %q", info.ExternalIP)
	}
}

func TestDetectProvider_unknown(t *testing.T) {
	info, err := detectProvider(stubResolver{ip: "8.8.8.8"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ProviderSlug != "unknown" {
		t.Errorf("want slug unknown, got %q", info.ProviderSlug)
	}
	if info.CompanyName != "Unknown" {
		t.Errorf("want CompanyName Unknown, got %q", info.CompanyName)
	}
}

func TestDetectProvider_resolverError(t *testing.T) {
	_, err := detectProvider(stubResolver{err: errors.New("network down")})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDetectProvider_invalidIP(t *testing.T) {
	_, err := detectProvider(stubResolver{ip: "not-an-ip"})
	if err == nil {
		t.Fatal("expected error for invalid IP, got nil")
	}
}
