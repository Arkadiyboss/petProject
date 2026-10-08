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

type HandlerApi interface {
	NewRequestRegister()
	NewRequestLogin()
	TokenValidate()
}

type Handler struct {
	Response http.ResponseWriter
	Request  *http.Request
	Internal Internal
}

type Internal struct {
	Pool   *pgxpool.Pool
	Config *config.Config
}

func NewInternal(pool *pgxpool.Pool, config *config.Config) *Internal {

	return &Internal{Pool: pool,
		Config: config}
}

func NewHandler(w http.ResponseWriter, r *http.Request, inter *Internal) *Handler {

	NewHand := Handler{Response: w,
		Request:  r,
		Internal: *inter}

	return &NewHand
}

func (h *Handler) NewRequestRegister() {

	login, password, errCode := LoginPasswordValidate(h.Response, h.Request)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	respondInterface := auth.NewRequest(h.Internal.Config, h.Internal.Pool, context.Background())

	respond, errCode := respondInterface.UserRegister(login, password)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	h.Response.Header().Set("Authorization", respond.AccessToken)
	h.Response.WriteHeader(http.StatusOK)
	json.NewEncoder(h.Response).Encode(respond.Message)

}

func (h *Handler) NewRequestLogin() {

	login, password, errCode := LoginPasswordValidate(h.Response, h.Request)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	respondInterface := auth.NewRequest(h.Internal.Config, h.Internal.Pool, context.Background())

	respond, errCode := respondInterface.UserLogin(login, password, h.Internal.Config, h.Internal.Pool)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	h.Response.Header().Set("Authorization", respond.AccessToken)
	h.Response.Header().Set("Allow", respond.RefreshToken)
	h.Response.WriteHeader(http.StatusOK)
	json.NewEncoder(h.Response).Encode(respond.Message)

}

func (h *Handler) TokenValidate() {

	respondInterface := auth.NewRequest(h.Internal.Config, h.Internal.Pool, context.Background())

	if h.Request.Method != http.MethodGet {
		httpErrCode, errText := FindError(4001)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	token := h.Request.Header.Get("Authorization")

	if token == "" {
		httpErrCode, errText := FindError(4006)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	respond, errCode := respondInterface.Verify(token)

	if errCode != 0 {
		httpErrCode, errText := FindError(errCode)
		http.Error(h.Response, errText, httpErrCode)
		return
	}

	h.Response.Header().Set("Authorization", respond.AccessToken)
	h.Response.WriteHeader(http.StatusOK)
	json.NewEncoder(h.Response).Encode(respond.Message)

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
