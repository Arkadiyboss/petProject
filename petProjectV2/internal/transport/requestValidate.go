package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"petProjectV2/config"
	auth "petProjectV2/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RequestResult struct {
	Message      string
	AccessToken  string
	RefreshToken string
}

type Handler interface {
	NewRequestRegister(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config)
	NewRequestLogin(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config)
	TokenValidate(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config)
}

type HandlerApi struct {
	Handler Handler
}

func NewHandler() HandlerApi {
	return HandlerApi{}
}

func NewRequestRegister(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config) {

	login, password, errCode := LoginPasswordValidate(w, r)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(w, errText, httpErrCode)
		return
	}

	respondInterface := auth.NewRequest(config, pool, context.Background())

	respond, errCode := respondInterface.UserRegister(login, password)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(w, errText, httpErrCode)
		return
	}

	w.Header().Set("Authorization", respond.AccessToken)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respond.Message)

}

func NewRequestLogin(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config) {

	login, password, errCode := LoginPasswordValidate(w, r)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(w, errText, httpErrCode)
		return
	}

	respondInterface := auth.NewRequest(config, pool, context.Background())

	respond, errCode := respondInterface.UserLogin(login, password, config, pool)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(w, errText, httpErrCode)
		return
	}

	w.Header().Set("Authorization", respond.AccessToken)
	w.Header().Set("Allow", respond.RefreshToken)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respond.Message)

}

func TokenValidate(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, config *config.Config) {

	respondInterface := auth.NewRequest(config, pool, context.Background())

	if r.Method != http.MethodGet {
		httpErrCode, errText := FindError(4001)
		http.Error(w, errText, httpErrCode)
		return
	}

	token := r.Header.Get("Authorization")

	if token == "" {
		httpErrCode, errText := FindError(4006)
		http.Error(w, errText, httpErrCode)
		return
	}

	respond, errCode := respondInterface.Verify(token)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(w, errText, httpErrCode)
		return
	}

	w.Header().Set("Authorization", respond.AccessToken)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respond.Message)

}

func LoginPasswordValidate(w http.ResponseWriter, r *http.Request) (string, string, int) {

	if r.Method != http.MethodGet {
		return "", "", 400
	}

	login, password, ok := r.BasicAuth()

	if !ok {
		return "", "", 500
	}

	if login == "" {
		return "", "", 400
	}
	if password == "" {
		return "", "", 400
	}
	return login, password, 0
}
