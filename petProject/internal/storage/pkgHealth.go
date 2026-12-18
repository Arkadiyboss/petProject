package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(conn string) (*pgxpool.Pool, error) {

	pool, err := pgxpool.New(context.Background(), conn)

	if err != nil {
		fmt.Println("Не получается подключиться к БД", err)
		return pool, err
	}

	err = pool.Ping(context.Background())
	if err != nil {
		fmt.Println("Не получается подключиться к БД", err)
		return pool, err

	}

	return pool, err
}
