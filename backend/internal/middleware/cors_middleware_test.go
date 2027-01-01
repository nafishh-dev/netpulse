package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSAllowsConfiguredOriginAndRejectsOtherOrigin(t *testing.T) {
	handler := CORS([]string{"http://localhost:5173"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, test := range []struct {
		name       string
		origin     string
		wantStatus int
		wantExpose string
	}{
		{name: "allowed", origin: "http://localhost:5173", wantStatus: http.StatusNoContent, wantExpose: "Retry-After"},
		{name: "not allowed", origin: "https://attacker.example", wantStatus: http.StatusForbidden, wantExpose: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Origin", test.origin)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if got := response.Header().Get("Access-Control-Expose-Headers"); got != test.wantExpose {
				t.Fatalf("Access-Control-Expose-Headers = %q, want %q", got, test.wantExpose)
			}
			if test.wantStatus == http.StatusNoContent {
				if got := response.Header().Get("Access-Control-Allow-Origin"); got != test.origin {
					t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, test.origin)
				}
				if got := response.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, PUT, DELETE, OPTIONS" {
					t.Fatalf("Access-Control-Allow-Methods = %q, want %q", got, "GET, POST, PUT, DELETE, OPTIONS")
				}
				if got := response.Header().Get("Access-Control-Allow-Headers"); got != "Authorization, Content-Type" {
					t.Fatalf("Access-Control-Allow-Headers = %q, want %q", got, "Authorization, Content-Type")
				}
			}
		})
	}
}
