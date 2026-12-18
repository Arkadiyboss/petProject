package service

import (
	pass "better/internal/service/password"
	"better/internal/storage"
	"context"
	"errors"
	"fmt"
	"time"

	config "better/internal/config"

	"github.com/golang-jwt/jwt/v5"

	"crypto/rand"
)

type Repository interface {
	UserRegister(context.Context, string, string, string, time.Duration) (int, error)
	TokenVerify(context.Context, string) (string, time.Time, error)
	UserCheckByLogin(context.Context, string) (*storage.User, error)
	UpdateRefreshToken(context.Context, string, string, time.Duration) error
}

type NewAuth struct {
	Config *config.Config
	rep    Repository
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

func New(config *config.Config, rep Repository) *NewAuth {
	return &NewAuth{Config: config,
		rep: rep}
}

func (r *NewAuth) UserRegister(ctx context.Context, login string, password string) (int, error) {

	var JWT Token

	user, err := r.rep.UserCheckByLogin(ctx, login)

	if user != nil {
		return 0, errRegisterAlready
	}

	if err != nil {
		return 0, fmt.Errorf("FindLoginError: %w", err)
	}

	envPass, err := pass.EncryptHash(password)

	if err != nil {
		return 0, fmt.Errorf("EncryptPass: %w", err)
	}

	JWT.Refresh = r.NewRefreshToken()

	id, err := r.rep.UserRegister(ctx, login, envPass, JWT.Refresh, RefreshTokenLiveTime)

	if err != nil {
		return 0, fmt.Errorf("Repository UserRegister error: %w", err)
	}

	return id, nil
}

func (r *NewAuth) UserLogin(ctx context.Context, login, password string) (*Token, error) {

	var JWT Token

	user, err := r.rep.UserCheckByLogin(ctx, login)

	if err != nil {
		if storage.UserIsFound(err) {
			return nil, errUserValidate
		}
		return nil, fmt.Errorf("FindLoginError: %w", err)
	}

	if user == nil {
		return nil, errUserValidate
	}

	err = pass.ValidateHash(user.PasswordHash, password)

	if err != nil {
		return nil, errUserValidate
	}

	JWT.Refresh = r.NewRefreshToken()

	JWT.Access, err = r.NewAccessToken(user.Login)

	if err != nil {
		return nil, errInternal
	}

	hashRefresh, err := pass.EncryptHash(JWT.Refresh)

	if err != nil {
		return nil, err
	}

	err = r.rep.UpdateRefreshToken(ctx, login, hashRefresh, RefreshTokenLiveTime)

	if err != nil {
		return nil, errInternal
	}

	return &JWT, nil

}

func (r *NewAuth) VerifyAccessToken(ctx context.Context, token string) error {

	login, err := r.DecodeAccessToken(token)

	if err != nil {
		if errors.Is(err, errTokenExpired) {
			return err
		}
		return errTokenInvalid
	}

	user, err := r.rep.UserCheckByLogin(ctx, login)

	if err != nil {
		return errTokenInvalid
	}

	if user == nil {
		return errTokenInvalid
	}

	return nil

}

func (r *NewAuth) VerifyRefreshToken(ctx context.Context, access string, refresh string) (string, string, error) {

	login, err := r.DecodeAccessToken(access)

	if err != nil {
		if errors.Is(err, errTokenExpired) {
			return "", "", err
		}
		return "", "", errTokenInvalid
	}

	dbRefreshToken, expires_at, err := r.rep.TokenVerify(ctx, login)

	if err != nil {
		return "", "", fmt.Errorf("VerifyRefreshToken err: %w", err)
	}

	err = pass.ValidateHash(dbRefreshToken, refresh)

	if err != nil {
		return "", "", errTokenInvalid
	}

	now := time.Now()

	if now.After(expires_at) {
		return "", "", errTokenExpired
	}

	newAccessToken, err := r.NewAccessToken(login)

	if err != nil {
		return "", "", err
	}

	newRefreshToken := r.NewRefreshToken()

	hashRefresh, err := pass.EncryptHash(newRefreshToken)

	if err != nil {
		return "", "", err
	}

	err = r.rep.UpdateRefreshToken(ctx, login, hashRefresh, RefreshTokenLiveTime)

	if err != nil {
		return "", "", errInternal
	}

	return newAccessToken, newRefreshToken, nil
}

func (r *NewAuth) NewAccessToken(login string) (string, error) {
	secret := r.Config.Secret.JwtSecret
	if secret == "" {
		return "", errInternal
	}

	claims := AccessClaims{
		Login: login,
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

	refreshToken := rand.Text()

	// avaliableSymbols := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
	// var refreshToken string
	// for i := 0; i <= r.Config.JWT.LenghtPass-1; i++ {
	// 	symbol := rand.Intn(cap(avaliableSymbols))
	// 	refreshToken = refreshToken + avaliableSymbols[symbol]
	// }

	return refreshToken
}

func (r *NewAuth) DecodeAccessToken(token string) (string, error) {
	secret := r.Config.Secret.JwtSecret
	if secret == "" {
		return "", errInternal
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
			return "", errTokenExpired
		}
		return "", errTokenInvalid
	}

	if !parsedToken.Valid || claims.Login == "" {
		return "", errTokenInvalid
	}

	return claims.Login, nil
}

func IsBussinesError(err error) bool {

	switch {
	case errors.Is(err, errRegisterAlready):
		return true
	case errors.Is(err, errUserValidate):
		return true
	case errors.Is(err, errTokenInvalid):
		return true
	case errors.Is(err, errTokenExpired):
		return true
	default:
		return false
	}

}

func IsInternalError(err error) bool {
	switch {
	case errors.Is(err, errInternal):
		return true
	default:
		return false
	}
}
