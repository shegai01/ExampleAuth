package config

type Config struct {
	Port    string `env:"PORT"`
	Jwt_key string `env:"SECRET_KEY"`
}
