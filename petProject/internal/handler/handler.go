package handler

import (
	config "better/internal/config"
	auth "better/internal/service"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HandlerApi interface {
	NewRequestRegister()
	NewRequestLogin()
	TokenValidate()
	RespondWithError(error)
}

type Handler struct {
	Response http.ResponseWriter
	Request  *http.Request
	Internal Internal
	ctx      context.Context
}

type Internal struct {
	Pool   *pgxpool.Pool
	Config *config.Config
	UserService auth.NewAuth
}


func NewInternal(pool *pgxpool.Pool, config *config.Config, UserService *auth.NewAuth) *Internal {

	return &Internal{Pool: pool,
		Config: config,
	UserService: *UserService,}
}

func NewRequest(w http.ResponseWriter, r *http.Request, inter *Internal) *Handler {

	NewHand := Handler{Response: w,
		Request:  r,
		Internal: *inter,}

	return &NewHand
}

func StartServer(inter *Internal) {

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		h := NewRequest(w, r, inter)
		h.NewRequestRegister()
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		h := NewRequest(w, r, inter)
		h.NewRequestLogin()
	})

	http.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		h := NewRequest(w, r, inter)
		h.TokenValidate()
	})

}

func (h *Handler) NewRequestRegister() {

	login, password, err := LoginPasswordValidate(h.Response, h.Request)

	if err != nil {
		h.RespondWithError(err)
		return
	}

	id, err := h.Internal.UserService.UserRegister(login, password)

	if err != nil {
		h.RespondWithError(err)
		return
	}

	h.Response.WriteHeader(http.StatusCreated)
	json.NewEncoder(h.Response).Encode(id)

}

func (h *Handler) NewRequestLogin() {

	login, password, err := LoginPasswordValidate(h.Response, h.Request)

	if err != nil {
		h.RespondWithError(err)
		return
	}

	token, err := h.Internal.UserService.UserLogin(login, password)

	if err != nil {
		h.RespondWithError(err)
		return
	}

	h.Response.Header().Set("Access-Token", token.Access)
    h.Response.Header().Set("Refresh-Token", token.Refresh)
	h.Response.WriteHeader(http.StatusOK)

}

func (h *Handler) TokenValidate() {

	token := h.Request.Header.Get("Authorization")

	if token == "" {
		h.RespondWithError(ErrTokenEmpty)
		return
	}

	newToken, err := h.Internal.UserService.VerifyAccessToken(token)

	if err != nil {
		h.RespondWithError(err)
		return
	}

	h.Response.Header().Set("Access-Token", newToken.Access)
	h.Response.WriteHeader(http.StatusOK)

}

func LoginPasswordValidate(w http.ResponseWriter, r *http.Request) (string, string, error) {

	if r.Method != http.MethodGet {
		return "", "", ErrInvalidMethod
	}

	login, password, ok := r.BasicAuth()

	if !ok {
		return "", "", ErrInvalidRequest
	}

	if login == "" {
		return "", "", ErrLoginEmpty
	}
	if password == "" {
		return "", "", ErrPasswordEmpty
	}
	return login, password, nil

}

func (h *Handler) RespondWithError(err error) {

	status, msg := mapError(err)

	h.Response.Header().Set("Content-Type", "application/json")
	h.Response.WriteHeader(status)
	json.NewEncoder(h.Response).Encode(msg)

}

func mapError(err error) (int, string) {

	switch {
	case errors.Is(err, auth.ErrNotFound):
		return http.StatusNotFound, "user not found"
	case errors.Is(err, auth.ErrInvalidInfo):
		return http.StatusUnauthorized, "invalid credentials"
	case errors.Is(err, auth.ErrRegisterAlready):
		return http.StatusConflict, "user already exists"
	case errors.Is(err, auth.ErrTokenExpired):
		return http.StatusUnauthorized, "token expired"
	case errors.Is(err, auth.ErrTokenInvalid):
		return http.StatusUnauthorized, "invalid token"
	case errors.Is(err, ErrInvalidMethod):
		return http.StatusBadRequest, "incorect request"
	case errors.Is(err, ErrInvalidRequest):
		return http.StatusBadRequest, "incorect request"
	case errors.Is(err, ErrLoginEmpty):
		return http.StatusBadRequest, "incorect request"
	case errors.Is(err, ErrPasswordEmpty):
		return http.StatusBadRequest, "incorect request"
	default:
		fmt.Println(err)
		return http.StatusInternalServerError, "internal error"
	}
}
