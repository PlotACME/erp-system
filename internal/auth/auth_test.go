package auth

import (
	"errors"
	"testing"

	"acme-erp/internal/store"
)

func TestRegisterLoginAndToken(t *testing.T) {
	st := store.New()
	s := New("test-secret", st)

	u, err := s.Register("alice", "s3cret", "Alice", "Product Manager")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.PasswordHash == "s3cret" {
		t.Fatal("password must be stored hashed")
	}

	token, logged, err := s.Login("alice", "s3cret")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if logged.ID != u.ID {
		t.Fatalf("want user %d, got %d", u.ID, logged.ID)
	}

	claims, err := s.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.Username != "alice" || claims.Role != "Product Manager" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	st := store.New()
	s := New("test-secret", st)
	if _, err := s.Register("bob", "right", "Bob", "Product Manager"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, _, err := s.Login("bob", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials, got %v", err)
	}
}

func TestParseTokenRejectsTampered(t *testing.T) {
	st := store.New()
	s := New("test-secret", st)
	u, _ := s.Register("carol", "pw", "Carol", "Product Manager")
	token, _ := s.IssueToken(u)
	if _, err := s.ParseToken(token + "x"); err == nil {
		t.Fatal("want error for tampered token")
	}
}
