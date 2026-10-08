package main

import (
	"fmt"
	"net/http"
	"os"
	"petProjectV2/config"
	pkg "petProjectV2/internal/repository"
	"petProjectV2/internal/transport"
)

func main() {

	fmt.Println(os.Getenv("jwtSecret"))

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
