package main

import (
	config "better/internal/config"
	transport "better/internal/handler"
	internal "better/internal/service"
	pkg "better/internal/storage"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	config := config.LoadConfig()

	connString := config.DB.Adress + config.Secret.DbSecret + config.DB.Host + config.DB.Port + config.DB.Name + config.DB.Sslmode

	pgxConfig, err := pgxpool.ParseConfig(connString)

	if err != nil {
		fmt.Println(err)
		return
	}

	pool, err := pkg.ConnectDB(pgxConfig.ConnString())

	if err != nil {
		fmt.Println("Не получается подключиться к БД", err)
		return
	}

	rep := pkg.NewDB(pool)

	service := internal.New(config, rep)

	inter := transport.NewInternal(service)

	inter.StartServer(inter)

	fmt.Println("Сервер запущен")
	err = http.ListenAndServe(config.Server.Port, nil)

	if err != nil {
		fmt.Println(err)
		panic(err)
	}
}
