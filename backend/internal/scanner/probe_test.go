package scanner_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
	"github.com/nafishh-dev/netpulse/backend/internal/scanner"
	"github.com/nafishh-dev/netpulse/backend/internal/service"
)

func TestProbeRecordsHTTPResponses(t *testing.T) {
	for _, test := range []struct {
		statusCode int
		wantStatus domain.ScanStatus
	}{
		{statusCode: http.StatusOK, wantStatus: domain.ScanStatusUp},
		{statusCode: http.StatusNotFound, wantStatus: domain.ScanStatusDown},
		{statusCode: http.StatusInternalServerError, wantStatus: domain.ScanStatusDown},
	} {
		t.Run(fmt.Sprintf("status_%d", test.statusCode), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if got := request.Method; got != http.MethodGet {
					t.Errorf("request method = %q, want GET", got)
				}
				if got := request.UserAgent(); got != "NetPulse/1.0" {
					t.Errorf("User-Agent = %q, want NetPulse/1.0", got)
				}
				writer.Header().Set("Strict-Transport-Security", "max-age=31536000")
				writer.WriteHeader(test.statusCode)
			}))
			defer server.Close()

			result, err := scanner.Probe(context.Background(), server.URL, server.Client())
			if err != nil {
				t.Fatalf("Probe() error = %v", err)
			}
			if result.StatusCode != test.statusCode {
				t.Errorf("status code = %d, want %d", result.StatusCode, test.statusCode)
			}
			if result.Status != test.wantStatus {
				t.Errorf("status = %q, want %q", result.Status, test.wantStatus)
			}
			if result.LatencyMS < 0 {
				t.Errorf("latency_ms = %d, want non-negative value", result.LatencyMS)
			}
			if result.SecurityScore != 20 || result.Grade != domain.GradeF {
				t.Errorf("security assessment = %d/%s, want 20/F", result.SecurityScore, result.Grade)
			}
		})
	}
}

func TestProbeEnforcesFiveSecondTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	}))
	defer server.Close()

	started := time.Now()
	result, err := scanner.Probe(context.Background(), server.URL, server.Client())
	if err == nil {
		t.Fatal("Probe() succeeded for a handler that waits past the deadline")
	}
	if result.Status != domain.ScanStatusDown {
		t.Errorf("status = %q, want DOWN", result.Status)
	}
	if result.LatencyMS < 4000 || result.LatencyMS > 6000 {
		t.Errorf("latency_ms = %d, want approximately 5000", result.LatencyMS)
	}
	if elapsed := time.Since(started); elapsed > 7*time.Second {
		t.Errorf("probe timeout took too long: %s", elapsed)
	}
}

func TestProbeLimitsRedirects(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		hop := request.URL.Query().Get("hop")
		if hop == "" {
			hop = "0"
		}
		nextHop := 0
		if _, err := fmt.Sscanf(hop, "%d", &nextHop); err != nil {
			t.Errorf("parse redirect hop %q: %v", hop, err)
		}
		writer.Header().Set("Location", fmt.Sprintf("/?hop=%d", nextHop+1))
		writer.WriteHeader(http.StatusFound)
	}))
	defer server.Close()

	result, err := scanner.Probe(context.Background(), server.URL, server.Client())
	if err == nil || !strings.Contains(err.Error(), "redirect limit") {
		t.Fatalf("Probe() error = %v, want redirect limit error", err)
	}
	if result.Status != domain.ScanStatusDown {
		t.Errorf("status = %q, want DOWN", result.Status)
	}
	if got, want := requests.Load(), int32(6); got != want {
		t.Errorf("server handled %d requests, want %d before rejecting the sixth redirect", got, want)
	}
}

func TestProbeDoesNotReadLargeResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		_, err := writer.Write([]byte(strings.Repeat("x", 1<<20)))
		if err != nil {
			t.Errorf("write large response: %v", err)
		}
	}))
	defer server.Close()

	result, err := scanner.Probe(context.Background(), server.URL, server.Client())
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if result.StatusCode != http.StatusOK || result.Status != domain.ScanStatusUp {
		t.Errorf("result status = %s/%d, want UP/200", result.Status, result.StatusCode)
	}
}

func TestProbeUsesProductionAntiSSRFClient(t *testing.T) {
	client := service.NewURLValidator().SafeHTTPClient()
	result, err := scanner.Probe(context.Background(), "http://127.0.0.1:80/", client)
	if err == nil || !strings.Contains(err.Error(), "target IP is not public") {
		t.Fatalf("Probe() error = %v, want production Anti-SSRF rejection", err)
	}
	if result.Status != domain.ScanStatusDown {
		t.Errorf("status = %q, want DOWN", result.Status)
	}
}

func TestProductionAntiSSRFClientRejectsLoopbackRedirect(t *testing.T) {
	client := service.NewURLValidator().SafeHTTPClient()
	redirect, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"http://127.0.0.1:80/",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	origin, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"https://public.example/",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = client.CheckRedirect(redirect, []*http.Request{origin})
	if err == nil || !strings.Contains(err.Error(), "target IP is not public") {
		t.Fatalf("CheckRedirect() error = %v, want production Anti-SSRF rejection", err)
	}
}

func TestProbeDoesNotMutateInjectedHTTPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	expectedErr := errors.New("original redirect check")
	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return expectedErr
	}
	_, err := scanner.Probe(context.Background(), server.URL, client)
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	request, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(request, []*http.Request{request}); !errors.Is(err, expectedErr) {
		t.Fatalf("injected CheckRedirect() error = %v, want original callback error", err)
	}
}
