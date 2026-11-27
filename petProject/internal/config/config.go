package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	DB       DB       `json:"db"`
	Server   server   `json:"server"`
	JWT      JWT      `json:"jwt"`
	Password password `json:"password"`
	Secret   secret   `json:"secret"`
}

type DB struct {
	Adress  string `json:"adress"`
	Port    string `json:"port"`
	Sslmode string `json:"sslmode"`
}

type server struct {
	Port string `json:"port"`
}

type JWT struct {
	LenghtPass int `json:"lenghtPass"`
}

type password struct {
	Key string `json:"key"`
}

type secret struct {
	JwtSecret string `json:"jwtSecret"`
	DbSecret  string `json:"dbSecret"`
}

const (
	TESTJWTKey = "arkadiy-boss"
	TESTDBKey  = "123"
)

func LoadConfig() *Config {

	newConfig := Config{}

	byteConfig, err := os.ReadFile("/app/config.json")

	if err != nil {
		fmt.Println("Ошибка чтения файла: ")
		panic(err)
	}

	json.Unmarshal(byteConfig, &newConfig)

	newConfig.Secret.JwtSecret, newConfig.Secret.DbSecret = ReadSecret()

	return &newConfig
}

func ReadSecret() (string, string) {

	JWTSecret := os.Getenv("jwtSecret")

	if JWTSecret == "" {
		JWTSecret = viper.GetString(TESTJWTKey)
	}

	DBSecret := os.Getenv("dbPass")

	if DBSecret == "" {
		DBSecret = TESTDBKey
	}

	return JWTSecret, DBSecret

}
