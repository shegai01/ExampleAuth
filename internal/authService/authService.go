package authservice

import (
	auth_v1 "auth_service/github.com/shegai01/auth_service"
	"context"
	"errors"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthService struct {
	auth_v1.UnimplementedAuthV1Server
	Users  map[string]string
	jwtKey []byte
}

func NewAuthService(jwtKey []byte) *AuthService {
	return &AuthService{
		Users: map[string]string{
			"user1": "pwd1234",
		},
		jwtKey: jwtKey,
	}
}

func (a *AuthService) Login(ctx context.Context, req *auth_v1.LoginRequest) (*auth_v1.LoginResponse, error) {

	hash, ok := a.Users[req.Name]
	if !ok {
		return nil, errors.New("hash, ok := a.users[req.Name]")
	}

	passHash, err := HashPassword(hash)
	if err != nil {
		return nil, errors.New("invalid password")
	}

	if err := ComparePassword(passHash, hash); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid password")
	}

	log.Println("return auth_v1.LoginResponse")

	refresh, err := a.GenerateToken(req.Name, req.Password, time.Hour*24)
	if err != nil {
		log.Println("GenerateToken error:", err)

		return nil, errors.New("GenerateToken(req.Name, req.Password, time.Hour*24)")
	}

	return &auth_v1.LoginResponse{
		RefreshToken: refresh,
	}, nil
}

func (a *AuthService) GetAccessToken(ctx context.Context, req *auth_v1.GetAccessTokenRequest) (*auth_v1.GetAccessTokenResponse, error) {
	log.Println("GetAccessToken called with token:", req.RefreshToken)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	claims, err := a.ValidateToken(req.RefreshToken)
	if err != nil {
		log.Println("ValidateToken error:", err)

		return nil, errors.New("utils.ValidateToken(req.String(), string(a.jwtKey))")
	}

	access, err := a.GenerateToken(claims.UserName, claims.Role, 1*time.Minute)
	if err != nil {
		log.Println("GenerateToken error:", err)

		return nil, errors.New("s.parseToken(req.RefreshToken)")
	}

	log.Println("return &auth_v1.GetAccessTokenRespons")
	return &auth_v1.GetAccessTokenResponse{
		AccessToken: access,
	}, nil
}

func (a *AuthService) GetRefreshToken(ctx context.Context, req *auth_v1.GetRefreshTokenRequest) (resp *auth_v1.GetRefreshTokenResponse, err error) {
	log.Println("GetRefheshToken called with token:", req.RefreshToken)

	claims, err := a.ValidateToken(req.RefreshToken)
	if err != nil {
		log.Println("ValidateToken error:", err)

		return nil, errors.New("GetRefreshToken : ValidateToken(req.RefreshToken) ")

	}

	refreshToken, err := a.GenerateToken(claims.UserName, claims.Role, time.Minute*3)
	if err != nil {
		log.Println("GenerateToken error:", err)

		return nil, errors.New("getrefreshtoken : GenerateToken")
	}

	log.Println("auth_v1.GetAccessTokenResponse")

	return &auth_v1.GetRefreshTokenResponse{
		RefreshToken: refreshToken,
	}, nil
}
