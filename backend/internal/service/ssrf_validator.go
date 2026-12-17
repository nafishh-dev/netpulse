package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

type ipResolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

type URLValidator struct {
	resolver   ipResolver
	dnsTimeout time.Duration
	dialer     net.Dialer
}

func NewURLValidator() *URLValidator {
	return &URLValidator{
		resolver:   net.DefaultResolver,
		dnsTimeout: 3 * time.Second,
		dialer:     net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second},
	}
}

func (v *URLValidator) Validate(ctx context.Context, rawURL string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("%w: invalid URL", errInvalidTarget)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%w: only http and https are allowed", errInvalidTarget)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: URL userinfo is not allowed", errInvalidTarget)
	}
	if parsed.Hostname() == "" || parsed.Opaque != "" {
		return fmt.Errorf("%w: URL must include a hostname", errInvalidTarget)
	}
	if _, err := v.resolveAndCheck(ctx, parsed.Hostname()); err != nil {
		return err
	}
	return nil
}

func (v *URLValidator) SafeHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 nil,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("split target address: %w", err)
			}
			addresses, err := v.resolveAndCheck(ctx, host)
			if err != nil {
				return nil, err
			}
			return v.dialer.DialContext(ctx, network, net.JoinHostPort(addresses[0].String(), port))
		},
	}
	return &http.Client{
		Timeout:   5 * time.Second,
		Transport: transport,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return v.Validate(request.Context(), request.URL.String())
		},
	}
}

func (v *URLValidator) resolveAndCheck(ctx context.Context, host string) ([]netip.Addr, error) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return nil, fmt.Errorf("%w: local hostnames are not allowed", errInvalidTarget)
	}
	if address, err := netip.ParseAddr(host); err == nil {
		address = address.Unmap()
		if !isPublicAddress(address) {
			return nil, fmt.Errorf("%w: target IP is not public", errInvalidTarget)
		}
		return []netip.Addr{address}, nil
	}

	timeout := v.dnsTimeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	lookupCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	addresses, err := v.resolver.LookupIPAddr(lookupCtx, host)
	if err != nil {
		return nil, fmt.Errorf("%w: resolve target hostname: %v", errInvalidTarget, err)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("%w: hostname has no IP addresses", errInvalidTarget)
	}

	resolved := make([]netip.Addr, 0, len(addresses))
	for _, entry := range addresses {
		address, ok := netip.AddrFromSlice(entry.IP)
		if !ok {
			return nil, fmt.Errorf("%w: DNS returned an invalid IP address", errInvalidTarget)
		}
		address = address.Unmap()
		if !isPublicAddress(address) {
			return nil, fmt.Errorf("%w: hostname resolves to a non-public IP address", errInvalidTarget)
		}
		resolved = append(resolved, address)
	}
	return resolved, nil
}

func isPublicAddress(address netip.Addr) bool {
	if !address.IsValid() {
		return false
	}
	address = address.Unmap()
	if address.Zone() != "" || !address.IsGlobalUnicast() || address.IsPrivate() ||
		address.IsLoopback() || address.IsLinkLocalUnicast() || address.IsLinkLocalMulticast() ||
		address.IsMulticast() || address.IsUnspecified() {
		return false
	}
	if address.Is4() {
		cgnat, err := netip.ParsePrefix("100.64.0.0/10")
		if err != nil {
			return false
		}
		if cgnat.Contains(address) {
			return false
		}
	}
	return true
}

var errInvalidTarget = errors.New("invalid monitor URL")
