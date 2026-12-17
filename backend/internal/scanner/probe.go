package scanner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

const (
	probeTimeout    = 5 * time.Second
	maxRedirectHops = 5
	probeUserAgent  = "NetPulse/1.0"
)

func Probe(ctx context.Context, targetURL string, client *http.Client) (domain.ScanResult, error) {
	result := domain.ScanResult{Status: domain.ScanStatusDown}
	if client == nil {
		return result, fmt.Errorf("create HTTP probe: client is nil")
	}

	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(probeCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return result, fmt.Errorf("create HTTP probe request: %w", err)
	}
	request.Header.Set("User-Agent", probeUserAgent)

	probeClient := *client
	checkRedirect := client.CheckRedirect
	probeClient.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if checkRedirect != nil {
			if err := checkRedirect(request, via); err != nil {
				if errors.Is(err, http.ErrUseLastResponse) {
					return err
				}
				return fmt.Errorf("validate probe redirect: %w", err)
			}
		}
		if len(via) > maxRedirectHops {
			return fmt.Errorf("probe redirect limit exceeded: maximum %d hops", maxRedirectHops)
		}
		return nil
	}

	started := time.Now()
	response, err := probeClient.Do(request)
	result.LatencyMS = int(time.Since(started) / time.Millisecond)
	if err != nil {
		return result, fmt.Errorf("perform HTTP probe: %w", err)
	}
	defer response.Body.Close()

	result.StatusCode = response.StatusCode
	result.Status = domain.ScanStatusDown
	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices {
		result.Status = domain.ScanStatusUp
	}
	result.Headers, result.SecurityScore, result.Grade = GradeHeaders(response.Header)
	return result, nil
}
