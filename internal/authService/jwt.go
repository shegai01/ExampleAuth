package authservice

import (
	"auth_service/internal/models"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (a *AuthService) GenerateToken(UserName, role string, ttl time.Duration) (string, error) {
	claims := models.User{
		UserName: UserName,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(a.jwtKey)
}

func (a *AuthService) ValidateToken(tokenString string) (*models.User, error) {
	token, err := jwt.ParseWithClaims(tokenString, &models.User{}, func(token *jwt.Token) (interface{}, error) {

		return a.jwtKey, nil
	})

	if err != nil {
		return nil, err

	}
	// if err != nil {
	// 	return nil, fmt.Errorf("invalid token: %v", err)
	// }
	claims, ok := token.Claims.(*models.User)
	if !ok || !token.Valid {
		return nil, errors.New("token.Claims.(*Claims)")
	}

	return claims, nil
}
