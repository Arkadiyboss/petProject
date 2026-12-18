package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

type User struct {
	Id            int
	Login         string
	PasswordHash  string
	refresh_token string
	expires_at    time.Time
	created_at    time.Time
}

func NewDB(Pool *pgxpool.Pool) *DB {
	return &DB{Pool: Pool}
}



func (db *DB) UserRegister(ctx context.Context, login string, passwordHash string, refresh_token string, liveTime time.Duration) (int, error) {

	expires_at := time.Now().Add(liveTime)

	query := `INSERT INTO users (login, password_hash, refresh_token, expires_at) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int

	err := db.Pool.QueryRow(
		ctx,
		query,
		login,
		passwordHash,
		refresh_token,
		expires_at,
	).Scan(&id)

	if err != nil {
		fmt.Println(err)
		return 0, fmt.Errorf("UserRegister error %d, %w", err, errInternal)
	}

	return id, nil
}

func (db *DB) TokenVerify(ctx context.Context, login string) (string, time.Time, error) {

	query := `Select refresh_token, expires_at From users WHERE login = $1`

	var expires_at time.Time
	var refresh_token string

	err := db.Pool.QueryRow(
		ctx,
		query,
		login,
	).Scan(&refresh_token, &expires_at)

	fmt.Println(err, 55555)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return refresh_token, expires_at, errUserNotFound
		}
		return refresh_token, expires_at, errInternal
	}

	return refresh_token, expires_at, nil
}

func (db *DB) UserCheckByLogin(ctx context.Context, login string) (*User, error) {

	query := `Select id, login, password_hash, refresh_token, expires_at, created_at From users WHERE login = $1`

	var user User

	err := db.Pool.QueryRow(
		ctx,
		query,
		login,
	).Scan(&user.Id, &user.Login, &user.PasswordHash, &user.refresh_token, &user.expires_at, &user.created_at)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("Ошибка при поиске по логину: %w", err)
	}

	return &user, nil

}

func (db *DB) UpdateRefreshToken(ctx context.Context, login string, refresh string, liveTime time.Duration) error {

	expires_at := time.Now().Add(liveTime)

	query := `UPDATE users SET refresh_token = $1, expires_at = $2 WHERE login = $3`

	tag, err := db.Pool.Exec(
		ctx,
		query,
		refresh,
		expires_at,
		login,
	)

	if err != nil {
		fmt.Println(err)
		return errInternal
	}

	if tag.RowsAffected() == 0 {
		return errUserNotFound
	}

	return nil

}

func UserIsFound(err error) bool {
	return errors.Is(err, errUserNotFound)
}
