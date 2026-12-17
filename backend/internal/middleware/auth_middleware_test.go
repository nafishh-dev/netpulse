package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthAcceptsOnlyValidHS256BearerToken(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")
	handler := Auth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok || userID != 19 {
			t.Errorf("context user ID = %d, present = %t; want 19", userID, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	valid := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "19", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	validToken, err := valid.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	invalidMethod := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.RegisteredClaims{
		Subject: "19", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	invalidToken, err := invalidMethod.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "valid HS256", token: validToken, wantStatus: http.StatusNoContent},
		{name: "reject HS512", token: invalidToken, wantStatus: http.StatusUnauthorized},
		{name: "reject malformed subject", token: signedToken(t, secret, "not-an-id"), wantStatus: http.StatusUnauthorized},
		{name: "reject absent bearer", wantStatus: http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func signedToken(t *testing.T, secret []byte, subject string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: subject, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	signed, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
