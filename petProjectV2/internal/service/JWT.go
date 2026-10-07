package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"petProjectV2/config"
	"strings"
	"time"

	pass "petProjectV2/internal/service/password"
	"petProjectV2/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 4001 - Неверный метод запроса
// 4002 - Login не заполнен
// 4003 - Password не заполнен
// 4004 - Пользователь уже существует
// 4005 - Неверный пароль пользователя
// 4006 - Авторизационный токен пустой
// 4007 - Токен истек, залогиньтесь заново
// 5001 - Ошибка парсинга логина и пароля
// 5002 - Ошибка при шифровании пароля
// 5003 - Ошибка записи в БД
// 5004 - Ошибка при создании токена
// 5005 - Ошибка при попытке поиска токена
// 5006 - Ошибка при попытке обновления токена
// 5007 - Ошибка парсинга входящего токена

type UserService interface {
	UserRegister(login, password string) (*RequestResult, int)
	UserLogin(login, password string) (*RequestResult, int)
	Verify(token string) (*RequestResult, int)
}

type RequestResult struct {
	Message      string
	AccessToken  string
	RefreshToken string
	Config *config.Config
	Pool *pgxpool.Pool
	Ctx context.Context
}

type Token struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	jwt.RegisteredClaims
}

func (req *RequestResult) Verify(token string) (*RequestResult, int) {

	valid, errCode := DecodeAccessToken(token)

	if errCode != 0 {
		return nil, errCode
	}

	if !valid {
		return nil, 4007
	}

	var dbLogin string
	var dbPass string

	dbLogin, dbPass, errCode = pkg.VerifyToken(token, req.Pool)

	if errCode != 0 {
		return nil, errCode
	}

	updatedTimeToken, errCode := AccessToken(dbLogin, dbPass, req.Config.Secret.JwtSecret)

	if errCode != 0 {
		return nil, errCode
	}

	successText := "Токен успешно обновлен"

	return &RequestResult{
		AccessToken: updatedTimeToken,
		Message:     successText}, errCode

}

func AccessToken(login, password string, secret string) (string, int) {
	claims := Token{
		Login:     login,
		Password:  password,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))

	if err != nil {
		return "", 5004
	}

	return tokenString, 0
}

func DecodeAccessToken(pass string) (bool, int) {

	part := strings.Split(pass, ".")

	body, err := base64.RawURLEncoding.DecodeString(part[1])

	if err != nil {
		return false, 5007
	}

	var info map[string]interface{}

	err = json.Unmarshal(body, &info)

	if err != nil {
		return false, 5007
	}

	expired := info["exp"].(float64)

	if time.Now().Unix() > int64(expired) {
		return false, 5007
	}

	return true, 0

}

func RefreshToken(config *config.Config) string {
	avaliableSymbols := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
	var pass string
	for i := 0; i <= config.JWT.LenghtPass-1; i++ {
		symbol := rand.Intn(cap(avaliableSymbols))
		pass = pass + avaliableSymbols[symbol]
	}
	return pass
}

func (r *RequestResult) UserRegister(login string, password string) (*RequestResult, int) {



	query := `Select id From users Where "login" = $1`

	id, err := pkg.FindOrdinaryInt(query, login, r.Pool, r.Ctx)

	if err == nil {
		return nil, 4004
	}

	if id != 0 {
		return nil, 4004
	}

	envPass, err := pass.EncryptPass(password)

	if err != nil {
		return nil, 5002
	}

	id, err = pkg.RegisterUser(login, envPass, r.Pool, r.Ctx)

	if err != nil {
		return nil, 5003
	}

	successText := fmt.Sprint("Пользователь успешно создан, его айди: ", id)

	accessToken, errCode := AccessToken(login, password, r.Config.Secret.JwtSecret)

	if errCode != 0 {
		return nil, 5003
	}

	return &RequestResult{Message: successText,
		AccessToken: accessToken}, 0
}

func (r *RequestResult) UserLogin(login string, password string, config *config.Config, pool *pgxpool.Pool) (*RequestResult, int) {

	query := `Select id From users Where "login" = $1`

	id, err := pkg.FindOrdinaryInt(query, login, pool, r.Ctx)

	if err != nil {
		return nil, 404
	}

	query = `Select "passwordHash" From users Where "login" = $1`

	dbPass, err := pkg.FindOrdinaryString(query, login, pool, r.Ctx)

	if err != nil {
		return nil, 500
	}

	if id == 0 {
		return nil, 404
	}

	err = pass.ChechHashPass(dbPass, password)

	if err != nil {
		return nil, 4005
	}


	refresh := RefreshToken(config)

	access, errCode := AccessToken(login, dbPass, r.Config.Secret.JwtSecret)

	if errCode != 0 {
		return nil, 5004
	}

	success := pkg.UpdateSession(access, id, pool, r.Ctx)

	if !success {
		return nil, 5003
	}

	successText := "Логин выполнен успешно"

	return &RequestResult{Message: successText,
		AccessToken:  access,
		RefreshToken: refresh}, 0

}

func NewRequest(config *config.Config, pool *pgxpool.Pool, ctx context.Context) *RequestResult {
	return &RequestResult{Config: config,
	Pool: pool,
Ctx: ctx,}
}
