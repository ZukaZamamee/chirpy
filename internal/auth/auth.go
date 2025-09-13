package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	if len(password) > 72 {
		return "", errors.New("password must be shorter than 72 ")
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func CheckPasswordHash(password, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()
	nowUTC := jwt.NewNumericDate(now)
	expUTC := jwt.NewNumericDate(now.Add(expiresIn))

	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy",
		IssuedAt:  nowUTC,
		ExpiresAt: expUTC,
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtToken, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return jwtToken, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	keyFunc := func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(tokenSecret), nil
	}
	token, err := jwt.ParseWithClaims(tokenString, &claims, keyFunc)
	if err != nil {
		return uuid.Nil, err
	}
	if !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}
	if claims.Subject == "" {
		return uuid.Nil, fmt.Errorf("missing subject")
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	rawToken := headers.Get("Authorization")
	if strings.TrimSpace(rawToken) == "" {
		return "", errors.New("authorization header missing")
	}
	if !strings.HasPrefix(rawToken, "Bearer ") {
		return "", errors.New("invalid authorization scheme")
	}
	token := strings.TrimSpace(strings.TrimPrefix(rawToken, "Bearer "))
	if token == "" {
		return "", errors.New("token missing")
	}
	return token, nil
}

func MakeRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	refreshToken := hex.EncodeToString(b)

	return refreshToken, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	rawToken := headers.Get("Authorization")
	if strings.TrimSpace(rawToken) == "" {
		return "", errors.New("authorization header missing")
	}
	if !strings.HasPrefix(rawToken, "ApiKey ") {
		return "", errors.New("invalid authorization scheme")
	}
	apiKey := strings.TrimSpace(strings.TrimPrefix(rawToken, "ApiKey "))
	if apiKey == "" {
		return "", errors.New("apiKey missing")
	}
	return apiKey, nil
}
