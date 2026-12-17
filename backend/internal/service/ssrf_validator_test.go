package service

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"
)

type testResolver struct {
	ips map[string][]net.IPAddr
	err error
}

func (r testResolver) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.err != nil {
		return nil, r.err
	}
	return r.ips[host], nil
}

func ipAddresses(values ...string) []net.IPAddr {
	addresses := make([]net.IPAddr, 0, len(values))
	for _, value := range values {
		addresses = append(addresses, net.IPAddr{IP: net.ParseIP(value)})
	}
	return addresses
}

func TestURLValidatorValidate(t *testing.T) {
	validator := &URLValidator{
		resolver: testResolver{
			ips: map[string][]net.IPAddr{
				"public.example":     ipAddresses("8.8.8.8"),
				"private.example":    ipAddresses("8.8.8.8", "192.168.1.1"),
				"mapped.example":     ipAddresses("::ffff:127.0.0.1"),
				"carrier.example":    ipAddresses("100.64.0.1"),
				"unresolved.example": nil,
			},
		},
		dnsTimeout: time.Second,
	}

	tests := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{name: "public DNS host", rawURL: "https://public.example/status"},
		{name: "public IP", rawURL: "http://8.8.8.8"},
		{name: "reject unsupported scheme", rawURL: "ftp://public.example", wantErr: true},
		{name: "reject userinfo", rawURL: "https://user:secret@public.example", wantErr: true},
		{name: "reject localhost", rawURL: "http://localhost", wantErr: true},
		{name: "reject localhost suffix", rawURL: "http://service.localhost", wantErr: true},
		{name: "reject local suffix", rawURL: "http://service.local", wantErr: true},
		{name: "reject internal suffix", rawURL: "http://service.internal", wantErr: true},
		{name: "reject IPv4 loopback", rawURL: "http://127.0.0.1", wantErr: true},
		{name: "reject IPv6 loopback", rawURL: "http://[::1]", wantErr: true},
		{name: "reject IPv4-mapped IPv6 loopback", rawURL: "http://[::ffff:127.0.0.1]", wantErr: true},
		{name: "reject private IPv4", rawURL: "http://192.168.1.1", wantErr: true},
		{name: "reject private IPv6", rawURL: "http://[fc00::1]", wantErr: true},
		{name: "reject CGNAT IPv4", rawURL: "http://100.64.0.1", wantErr: true},
		{name: "reject IPv4 link-local", rawURL: "http://169.254.169.254", wantErr: true},
		{name: "reject IPv6 link-local", rawURL: "http://[fe80::1]", wantErr: true},
		{name: "reject unspecified", rawURL: "http://0.0.0.0", wantErr: true},
		{name: "reject IPv6 unspecified", rawURL: "http://[::]", wantErr: true},
		{name: "reject multicast", rawURL: "http://[ff02::1]", wantErr: true},
		{name: "reject DNS response containing private IP", rawURL: "https://private.example", wantErr: true},
		{name: "reject DNS response with mapped loopback", rawURL: "https://mapped.example", wantErr: true},
		{name: "reject DNS response with CGNAT", rawURL: "https://carrier.example", wantErr: true},
		{name: "reject empty DNS response", rawURL: "https://unresolved.example", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validator.Validate(context.Background(), test.rawURL)
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

type waitingResolver struct{}

func (waitingResolver) LookupIPAddr(ctx context.Context, _ string) ([]net.IPAddr, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestURLValidatorDNSLookupHasTimeout(t *testing.T) {
	validator := &URLValidator{resolver: waitingResolver{}, dnsTimeout: 10 * time.Millisecond}
	started := time.Now()
	err := validator.Validate(context.Background(), "https://slow.example")
	if err == nil {
		t.Fatal("Validate() succeeded for a timed-out DNS lookup")
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("DNS lookup timeout took %s", elapsed)
	}
}

func TestIsPublicAddressUnmapsIPv4MappedIPv6(t *testing.T) {
	address, err := netip.ParseAddr("::ffff:127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if isPublicAddress(address) {
		t.Fatal("mapped loopback address was accepted")
	}
}
