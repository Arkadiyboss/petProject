package internal

import (
	pass "better/internal/service/password"
	"better/internal/storage"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	config "better/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

type UserService interface {
	UserRegister(login, password string) (int, error)
	UserLogin(login, password string) (*Token, error)
	VerifyAccessToken(token string) (*Token, error)
}

type NewAuth struct {
	Config *config.Config
	rep    *pkg.DB
	Ctx    context.Context
}

type Token struct {
	Refresh string
	Access  string
}

const AccessTokenLiveTime = (60 * time.Minute)
const RefreshTokenLiveTime = (3600 * time.Minute)

type AccessClaims struct {
	Login string `json:"login"`
	jwt.RegisteredClaims
}

func New(config *config.Config, rep *pkg.DB, ctx context.Context) *NewAuth {
	return &NewAuth{Config: config,
		rep: rep,
		Ctx: ctx}
}

func (r *NewAuth) UserRegister(login string, password string) (int, error) {

	var JWT Token

	user, err := r.rep.UserCheckByLogin(login)

	if user != nil {
		return 0, ErrRegisterAlready
	}

	if err != nil {
		if errors.Is(err, pkg.ErrUserNotFound) {
			return 0, ErrNotFound
		}
		return 0, fmt.Errorf("FindLoginError: %w", err)
	}

	envPass, err := pass.EncryptPass(password)

	if err != nil {
		return 0, fmt.Errorf("EncryptPass: %w", err)
	}

	JWT.Refresh = r.NewRefreshToken()

	id, err := r.rep.UserRegister(login, envPass, JWT.Refresh, RefreshTokenLiveTime)

	if err != nil {
		return 0, fmt.Errorf("Repository UserRegister error: %w", err)
	}

	return id, nil
}

func (r *NewAuth) UserLogin(login, password string) (*Token, error) {

	var JWT Token

	user, err := r.rep.UserCheckByLogin(login)


	if err != nil {
		if errors.Is(err, pkg.ErrUserNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("FindLoginError: %w", err)
	}

	if user == nil {
		return nil, ErrUserValidate
	}

	err = pass.ChechHashPass(user.PasswordHash, password)

	if err != nil {
		return nil, ErrUserValidate
	}

	JWT.Refresh = r.NewRefreshToken()

	JWT.Access, err = r.NewAccessToken(user)

	if err != nil {
		return nil, ErrInternal
	}

	err = r.rep.UpdateAccessToken(login, JWT.Refresh, RefreshTokenLiveTime)

	if err != nil {
		return nil, ErrInternal
	}

	return &JWT, nil

}

func (r *NewAuth) VerifyAccessToken(token string) (*Token, error) {

	var JWT Token

	login, err := r.DecodeAccessToken(token)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	user, err := r.rep.UserCheckByLogin(login)

	if err != nil {
		return nil, ErrTokenInvalid
	}

	if user == nil {
		return nil, ErrTokenInvalid
	}

	JWT.Access, err = r.NewAccessToken(user)

	if err != nil {
		if errors.Is(err, pkg.ErrUserNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, fmt.Errorf("FindLoginError: %w", err)
	}

	return &JWT, nil

}

func (r *NewAuth) NewAccessToken(user *pkg.User) (string, error) {
	secret := r.Config.Secret.JwtSecret
	if secret == "" {
		return "", ErrInternal
	}

	claims := AccessClaims{
		Login: user.Login,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(AccessTokenLiveTime),
			),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return tokenString, nil
}

func (r *NewAuth) NewRefreshToken() string {

	avaliableSymbols := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
	var refreshToken string
	for i := 0; i <= r.Config.JWT.LenghtPass-1; i++ {
		symbol := rand.Intn(cap(avaliableSymbols))
		refreshToken = refreshToken + avaliableSymbols[symbol]
	}
	return refreshToken
}



func (r *NewAuth) DecodeAccessToken(token string) (string, error) {
	secret := r.Config.Secret.JwtSecret
	if secret == "" {
		return "", ErrInternal
	}

	claims := &AccessClaims{}

	parsedToken, err := jwt.ParseWithClaims(
		token,
		claims,
		func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) &&
			!errors.Is(err, jwt.ErrTokenSignatureInvalid) {
			return "", ErrTokenExpired
		}
		return "", ErrTokenInvalid
	}

	if !parsedToken.Valid || claims.Login == "" {
		return "", ErrTokenInvalid
	}

	return claims.Login, nil
}
