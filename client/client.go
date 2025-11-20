package main

import (
	"context"
	"log"

	pb "auth_service/github.com/shegai01/auth_service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return
	}
	defer conn.Close()

	client := pb.NewAuthV1Client(conn)
	loginResp, err := client.Login(context.Background(), &pb.LoginRequest{
		Name:     "user1",
		Password: "pwd1234",
	})
	if err != nil {
		log.Fatalln(err)
	}

	log.Println("log response", loginResp.RefreshToken)
	refreshResp, err := client.GetRefreshToken(context.Background(), &pb.GetRefreshTokenRequest{
		RefreshToken: loginResp.RefreshToken,
	})
	if err != nil {
		log.Fatalln(err)
	}

	accessResp, err := client.GetAccessToken(context.Background(), &pb.GetAccessTokenRequest{
		RefreshToken: refreshResp.RefreshToken,
	})

	log.Println(accessResp.AccessToken)
}
