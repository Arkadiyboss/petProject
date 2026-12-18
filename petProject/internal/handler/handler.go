package handler

import (
	auth "better/internal/service"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type HandlerApi interface {
	NewRequestRegister()
	NewRequestLogin()
	TokenValidate()
	RefreshTokenValidate()
	RespondWithError(error)
}

type UserService interface {
	UserRegister(context.Context, string, string) (int, error)
	UserLogin(context.Context, string, string) (*auth.Token, error)
	VerifyAccessToken(context.Context, string) (*auth.Token, error)
	VerifyRefreshToken(context.Context, string, string) (string, error)
}

type Handler struct {
	UserService auth.NewAuth
}

type Response struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewInternal(UserService *auth.NewAuth) *Handler {

	return &Handler{
		UserService: *UserService}
}

func (h *Handler) StartServer(inter *Handler) {

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		h.NewRequestRegister(w, r)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		h.NewRequestLogin(w, r)
	})

	http.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		h.TokenValidate(w, r)
	})
	http.HandleFunc("/refresh", func(w http.ResponseWriter, r *http.Request) {
		h.RefreshTokenValidate(w, r)
	})

}

func (h *Handler) NewRequestRegister(w http.ResponseWriter, r *http.Request) {

	login, password, err := LoginPasswordValidate(r)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}

	id, err := h.UserService.UserRegister(r.Context(), login, password)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(id)

}

func (h *Handler) NewRequestLogin(w http.ResponseWriter, r *http.Request) {

	login, password, err := LoginPasswordValidate(r)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}

	token, err := h.UserService.UserLogin(r.Context(), login, password)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}

	resp := Response{AccessToken: token.Access,
		RefreshToken: token.Refresh}

	byteResp, err := json.Marshal(resp)

	if err != nil {
		h.RespondWithError(w, errInternal)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(byteResp)
	w.WriteHeader(http.StatusOK)

}

func (h *Handler) TokenValidate(w http.ResponseWriter, r *http.Request) {

	prefixToken := r.Header.Get("Authorization")

	token, found := strings.CutPrefix(prefixToken, "BEARER ")


	if !found {
		h.RespondWithError(w, errTokenInvalid)
		return
	}

	if token == "" {
		h.RespondWithError(w, errTokenEmpty)
		return
	}

	err := h.UserService.VerifyAccessToken(r.Context(), token)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (h *Handler) RefreshTokenValidate(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		h.RespondWithError(w, errInvalidMethod)
		return
	}

	prefixAccess := r.Header.Get("Authorization")
	refresh := r.Header.Get("RefreshToken")

	token, found := strings.CutPrefix(prefixAccess, "BEARER ")


	if !found {
		h.RespondWithError(w, errTokenInvalid)
		return
	}


	if refresh == "" || token == "" {
		h.RespondWithError(w, errTokenEmpty)
		return
	}

	updatedAccessToken, updatedRefreshToken, err := h.UserService.VerifyRefreshToken(r.Context(), token, refresh)

	if err != nil {
		h.RespondWithError(w, err)
		return
	}


	resp := Response{AccessToken: updatedAccessToken, RefreshToken: updatedRefreshToken}

	byteResp, err := json.Marshal(resp)

	if err != nil {
		h.RespondWithError(w, errInternal)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(byteResp)
	w.WriteHeader(http.StatusOK)

}

func LoginPasswordValidate(r *http.Request) (string, string, error) {

	if r.Method != http.MethodPost {
		return "", "", errInvalidMethod
	}

	login, password, ok := r.BasicAuth()

	if !ok {
		return "", "", errInvalidRequest
	}

	if login == "" {
		return "", "", errLoginEmpty
	}
	if password == "" {
		return "", "", errPasswordEmpty
	}
	return login, password, nil

}

func (h *Handler) RespondWithError(w http.ResponseWriter, err error) {

	var status int
	var msg string

	switch {
	case auth.IsBussinesError(err):
		status = http.StatusBadRequest
		msg = err.Error()
	case auth.IsInternalError(err):
		status = http.StatusInternalServerError
		msg = err.Error()
	default:
		status, msg = mapError(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(msg)

}

func mapError(err error) (int, string) {

	switch {
	case errors.Is(err, errInvalidMethod) || errors.Is(err, errInvalidRequest) || errors.Is(err, errLoginEmpty) || errors.Is(err, errPasswordEmpty) || errors.Is(err, errTokenEmpty) || errors.Is(err, errTokenInvalid):
		return http.StatusBadRequest, err.Error()
	default:
		fmt.Println(err)
		return http.StatusInternalServerError, "internal error"
	}
}
