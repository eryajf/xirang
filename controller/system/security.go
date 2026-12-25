package system

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/eryajf/xirang/public/security"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

const (
	accessTTL    = 15 * time.Minute
	refreshTTL   = 7 * 24 * time.Hour
	argonMemory  = 64 * 1024
	argonTime    = 3
	argonThreads = 2
)

type accessClaims struct {
	SessionID   string `json:"sid"`
	AuthVersion uint64 `json:"ver"`
	jwt.RegisteredClaims
}

func hashPassword(password string) (string, error) {
	return security.HashPassword(password)
}

func verifyPassword(encoded, password string) bool {
	return security.VerifyPassword(encoded, password)
}

// burnPasswordCheck keeps the unknown-user login path close to the cost of a
// real Argon2 verification, avoiding a username timing oracle.
func burnPasswordCheck(password string) {
	salt := []byte("xirang-login-salt")
	_ = argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, 32)
}

func randomToken(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:]), nil
}

func (a *App) signAccessToken(user User, sessionID string) (string, error) {
	now := time.Now().UTC()
	jti, err := randomToken(16)
	if err != nil {
		return "", err
	}
	claims := accessClaims{SessionID: sessionID, AuthVersion: user.AuthVersion, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: a.cfg.Issuer, Audience: jwt.ClaimStrings{a.cfg.Audience}, Subject: strconv.FormatUint(uint64(user.ID), 10), ID: jti,
		IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)), ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(a.cfg.JWTSecret))
}

func (a *App) parseAccessToken(value string) (accessClaims, error) {
	var claims accessClaims
	token, err := jwt.ParseWithClaims(value, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(a.cfg.JWTSecret), nil
	}, jwt.WithIssuer(a.cfg.Issuer), jwt.WithAudience(a.cfg.Audience), jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		return accessClaims{}, errors.New("invalid access token")
	}
	return claims, nil
}
