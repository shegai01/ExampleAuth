package models

import "github.com/golang-jwt/jwt/v5"

type User struct {
	jwt.RegisteredClaims
	UserName string `json:"user"`
	Role     string `json:"role"`
}
