package main

import (
	"fmt"
	"net/http"
	"petProjectV2/config"
	"petProjectV2/internal/transport"
	"petProjectV2/internal/repository"
)

func main() {

	config := config.LoadConfig()

	connString := fmt.Sprint(config.DB.Adress + ":" + config.Secret.DbSecret + "@db" + config.DB.Port + "/mydb?sslmode=" + config.DB.Sslmode)

	pool, err := pkg.ConnectDB(connString)

	if err != nil {
		fmt.Println("Не получается подключиться к БД", err)
		return
	}

	defer pool.Close()

	go pkg.PingDB(pool, connString)

	transport.StartServer(pool, config)

	fmt.Println("Сервер запущен")
	http.ListenAndServe(config.Server.Port, nil)
}
