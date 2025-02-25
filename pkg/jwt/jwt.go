package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Payload struct {
	Email     string
	ExpiresAt time.Time
}

type JWT struct {
	Secret string
}

func NewJwt(secret string) *JWT { return &JWT{Secret: secret} }

func (j *JWT) Create(email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"Email":     email,
		"ExpiresAt": time.Now().Add(30 * time.Minute),
	})

	// secret, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	// if err != nil {
	// 	return "", err
	// }

	signedJwt, err := token.SignedString([]byte(j.Secret))
	if err != nil {
		return "", err
	}

	return signedJwt, nil
}

func (j *JWT) Parse(tokenString string) (bool, *Payload) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(j.Secret), nil
	})

	if err != nil {
		return false, nil
	}
	claims := token.Claims.(jwt.MapClaims)
	expiresAtStr := claims["ExpiresAt"].(string)

	expiresAt, err := time.Parse(time.RFC3339, expiresAtStr)
	if err != nil {
		return false, nil
	}

	return token.Valid, &Payload{
		Email:     claims["Email"].(string),
		ExpiresAt: expiresAt,
	}
}
