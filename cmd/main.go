package main

import (
	"log"
	"net"

	auth_v1 "auth_service/github.com/shegai01/auth_service"
	authservice "auth_service/internal/authService"

	"google.golang.org/grpc"
)

func main() {
	port := "50051"
	// port := os.Getenv("PORT")

	// jwtKey := os.Getenv("SECRET_KEY")
	jwtkey := "super_secret"

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(" net.Listen:")
	}

	server := grpc.NewServer()

	auth_v1.RegisterAuthV1Server(server, authservice.NewAuthService([]byte(jwtkey)))
	log.Println("auth server starting...")

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
