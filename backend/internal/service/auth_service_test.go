package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type memoryUserRepo struct {
	users  map[int64]domain.User
	nextID int64
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{users: make(map[int64]domain.User), nextID: 1}
}

func (r *memoryUserRepo) Create(_ context.Context, user *domain.User) error {
	for _, current := range r.users {
		if current.Email == user.Email {
			return domain.ErrConflict
		}
	}
	user.ID = r.nextID
	r.nextID++
	r.users[user.ID] = *user
	return nil
}

func (r *memoryUserRepo) GetByID(_ context.Context, id int64) (domain.User, error) {
	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (r *memoryUserRepo) GetByEmail(_ context.Context, email string) (domain.User, error) {
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

func TestAuthServiceRegisterAndLogin(t *testing.T) {
	repo := newMemoryUserRepo()
	secret := "01234567890123456789012345678901"
	service := NewAuthService(repo, secret, time.Hour)

	user, err := service.Register(context.Background(), " NetPulse ", "USER@example.com", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "NetPulse" || user.Email != "user@example.com" {
		t.Fatalf("registered user was not normalized: %#v", user)
	}
	if user.PasswordHash == "" || user.PasswordHash == "correct-horse" {
		t.Fatal("password was not stored as a hash")
	}
	if serialized, err := json.Marshal(user); err != nil {
		t.Fatal(err)
	} else if string(serialized) == "" || strings.Contains(string(serialized), user.PasswordHash) {
		t.Fatal("password hash was exposed in user JSON")
	}

	result, err := service.Login(context.Background(), "USER@example.com", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(result.Token, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		t.Fatalf("issued JWT is invalid: %v", err)
	}
	if claims.Subject != "1" {
		t.Fatalf("JWT subject = %q, want user ID 1", claims.Subject)
	}
}

func TestAuthServiceLoginUsesGenericCredentialError(t *testing.T) {
	service := NewAuthService(newMemoryUserRepo(), "01234567890123456789012345678901", time.Hour)
	for _, test := range []struct {
		name     string
		email    string
		password string
	}{
		{name: "unknown email", email: "missing@example.com", password: "correct-horse"},
		{name: "wrong password", email: "known@example.com", password: "wrong-password"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.name == "wrong password" {
				if _, err := service.Register(context.Background(), "Known", test.email, "correct-horse"); err != nil {
					t.Fatal(err)
				}
			}
			_, err := service.Login(context.Background(), test.email, test.password)
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("Login() error = %v, want generic credential error", err)
			}
		})
	}
}
