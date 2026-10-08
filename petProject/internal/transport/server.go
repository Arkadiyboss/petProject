package transport

import (
	Http "net/http"
	Config "petProjectV2/config"

	Pgxpool "github.com/jackc/pgx/v5/pgxpool"
)

func StartServer(pool *Pgxpool.Pool, config *Config.Config) {

	MakeErrors()

	internal := NewInternal(pool, config)

	Http.HandleFunc("/register", func(w Http.ResponseWriter, r *Http.Request) {
		hand := NewHandler(w, r, internal)
		HandlerApi.NewRequestRegister(hand)
	})


	Http.HandleFunc("/login", func(w Http.ResponseWriter, r *Http.Request) {
		hand := NewHandler(w, r, internal)
		HandlerApi.NewRequestLogin(hand)
	})

	
	Http.HandleFunc("/verify", func(w Http.ResponseWriter, r *Http.Request) {
		hand := NewHandler(w, r, internal)
		HandlerApi.TokenValidate(hand)
	})

}
