package main

import (
	config "better/internal/config"
	"better/internal/service"
	transport "better/internal/handler"
	pkg "better/internal/storage"
	"context"
	"fmt"
	"net/http"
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

	rep := pkg.New(pool, context.Background())

	service := internal.New(config, rep, context.Background())

	inter := transport.NewInternal(pool, config, service)

	transport.StartServer(inter)

	fmt.Println("Сервер запущен")
	err = http.ListenAndServe(config.Server.Port, nil)

	if err != nil {
		fmt.Println(err)
		panic(err)
	}
}
