package pkg

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	UserRegister(string, string, string, time.Duration) (int, error)
	UserLogin(string) (bool, error)
	TokenVerify(string) (time.Time, error)
	TokenLive(string) (bool, error)
	UserCheckByLogin(string) (*User, error)
	UpdateAccessToken(string, string, time.Duration) (error)
}

type DB struct {
	Pool *pgxpool.Pool
	Ctx  context.Context
}

type User struct {
	Id           int
	Login        string
	PasswordHash string
	access_token string
	expires_at   time.Time
	created_at time.Time
}

func New(Pool *pgxpool.Pool, Ctx context.Context) *DB {
	return &DB{Pool: Pool,
		Ctx: Ctx}
}

func (db *DB) UserRegister(login string, passwordHash string, access_token string, liveTime time.Duration) (int, error) {

	expires_at := time.Now().Add(liveTime)

	query := `INSERT INTO users (login, "passwordHash", access_token, expires_at) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int

	err := db.Pool.QueryRow(
		db.Ctx,
		query,
		login,
		passwordHash,
		access_token,
		expires_at,
	).Scan(&id)

	if err != nil {
		fmt.Println(err)
		return 0, ErrInternal
	}

	return id, nil
}

func (db *DB) TokenVerify(accesToken string) (time.Time, error) {

	query := `Select expires_at From users WHERE access_token = $1`

	var expires_at time.Time

	err := db.Pool.QueryRow(
		db.Ctx,
		query,
		accesToken,
	).Scan(&expires_at)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return expires_at, ErrUserNotFound
		}
		return expires_at, ErrInternal
	}

	return expires_at, nil
}

func (db *DB) UserCheckByLogin(login string) (*User, error) {

	query := `Select * From users WHERE login = $1`

	var user User

	err := db.Pool.QueryRow(
		db.Ctx,
		query,
		login,
	).Scan(&user.Id,&user.Login,&user.PasswordHash,&user.access_token,&user.expires_at,&user.created_at)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("Ошибка при поиске по логину: %w", err)
	}

	return &user, nil

}

func (db *DB) UpdateAccessToken(login string, accessToken string, liveTime time.Duration) error {

	expires_at := time.Now().Add(liveTime)

	query := `UPDATE users SET access_token = $1, expires_at = $2 WHERE login = $3`

	tag, err := db.Pool.Exec(
		db.Ctx,
		query,
		accessToken,
		expires_at,
		login,
	)

	if err != nil {
		fmt.Println(err)
		return ErrInternal
	}

	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil

}
