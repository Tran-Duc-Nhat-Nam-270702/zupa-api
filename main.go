package main

import (
	"encoding/json"
	"log"
	"net/http"
	"zupa/data"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	data.ConnectDatabase()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})
	r.Route("/account", func(r chi.Router) {
		r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
			var account data.Account

			err := json.NewDecoder(r.Body).Decode(&account)
			if err != nil {
				http.Error(w, "Invalid JSON in request body: "+err.Error(), http.StatusBadRequest)
				return
			}

			log.Printf("Received account data: %+v", account)

			token, err := data.Login(account)
			if err != nil {
				http.Error(w, "Account informations are not corrected ("+err.Error()+")", http.StatusBadRequest)
				return
			}

			w.Write([]byte(token))
		})

		r.Post("/signin", func(w http.ResponseWriter, r *http.Request) {
			var account data.Account

			err := json.NewDecoder(r.Body).Decode(&account)
			if err != nil {
				http.Error(w, "Invalid JSON in request body: "+err.Error(), http.StatusBadRequest)
				return
			}

			log.Printf("Received account data: %+v", account)

			token, err := data.Signin(account)
			if err != nil {
				http.Error(w, "Account informations are not corrected ("+err.Error()+")", http.StatusBadRequest)
				return
			}

			w.Write([]byte(token))
		})
	})
	http.ListenAndServe(":3000", r)
}
