// Package auth implements Authentication with golang-jwt/jwt. It issues and
// verifies the bearer tokens the APIs require and hashes passwords with
// bcrypt.
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"acme-erp/internal/model"
	"acme-erp/internal/store"
)

// ErrInvalidCredentials is returned when a login attempt fails.
var ErrInvalidCredentials = errors.New("invalid username or password")

// Claims is the JWT payload Authentication issues.
type Claims struct {
	UserID   int    `json:"uid"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Service issues and verifies tokens and manages credentials.
type Service struct {
	secret []byte
	store  *store.Store
}

// New returns a Service signed with the given secret.
func New(secret string, st *store.Store) *Service {
	if secret == "" {
		secret = "acme-erp-dev-secret-change-me"
	}
	return &Service{secret: []byte(secret), store: st}
}

// Register creates a user with a hashed password.
func (s *Service) Register(username, password, name, role string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.store.CreateUser(&model.User{
		Username:     username,
		PasswordHash: string(hash),
		Name:         name,
		Role:         role,
	})
}

// Login validates credentials and returns a token plus the user.
func (s *Service) Login(username, password string) (string, *model.User, error) {
	u, err := s.store.FindUserByUsername(username)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", nil, ErrInvalidCredentials
	}
	token, err := s.IssueToken(u)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

// IssueToken signs a token for the given user.
func (s *Service) IssueToken(u *model.User) (string, error) {
	claims := Claims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.Username,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

// ParseToken verifies a token and returns its claims.
func (s *Service) ParseToken(raw string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
