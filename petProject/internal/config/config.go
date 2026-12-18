package config

import (
	"encoding/json"
	"fmt"
	"os"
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
	Host    string `json:"host"`
	Port    string `json:"port"`
	Name    string `json:"name"`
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

func LoadConfig() *Config {

	newConfig := Config{}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "/app/config.json"
	}

	byteConfig, err := os.ReadFile(configPath)

	if err != nil {
		fmt.Println("Ошибка чтения файла: ")
		panic(err)
	}

	err = json.Unmarshal(byteConfig, &newConfig)

	if err != nil {
		fmt.Println("Ошибка json.unmarshal: ", err)
		panic(err)
	}

	newConfig.Secret.JwtSecret, newConfig.Secret.DbSecret = ReadSecret()

	return &newConfig
}

func ReadSecret() (string, string) {

	JWTSecret := os.Getenv("jwtSecret")

	if JWTSecret == "" {
		panic("jwtSecret Секрет не заполнен")
	}

	DBSecret := os.Getenv("dbPass")

	if DBSecret == "" {
		panic("dbPass Секрет не заполнен")
	}

	return JWTSecret, DBSecret

}
