package util

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
)

// apiTokenSecret signs long-lived API tokens issued to third-party
// integrations (distinct from the random session tokens used for
// browser logins).
var apiTokenSecret = []byte("tasknest-api-token-signing-key")

type apiTokenClaims struct {
	UserID string `json:"uid"`
	jwt.StandardClaims
}

// NewAPIToken issues a signed JWT for the given user, valid for ttl.
func NewAPIToken(userID string, ttl time.Duration) (string, error) {
	claims := apiTokenClaims{
		UserID: userID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(ttl).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(apiTokenSecret)
}

// ParseAPIToken validates a JWT previously issued by NewAPIToken and
// returns the associated user ID.
func ParseAPIToken(tokenStr string) (string, error) {
	claims := &apiTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return apiTokenSecret, nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("invalid api token")
	}
	return claims.UserID, nil
}
