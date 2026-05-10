package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
)

const UserIDContextKey = "userID"

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrMissingJWTSecret = errors.New("JWT_SECRET is not set")
)

type Claims struct {
	UserID int `json:"userId"`
	jwt.StandardClaims
}

func GenerateToken(userID int) (string, error) {

	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		return "", ErrMissingJWTSecret
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"userId": userID,
			"exp":    time.Now().Add(24 * time.Hour).Unix(),
		})

	return token.SignedString(secret)
}

func ValidateToken(tokenString string) (*Claims, error) {

	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		return nil, ErrMissingJWTSecret
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}

		return secret, nil
	})
	if err != nil || !token.Valid || claims.UserID == 0 {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
