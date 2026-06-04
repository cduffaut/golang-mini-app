package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func getUser(w http.ResponseWriter, r *http.Request) {
	user := User{ID: 1, Name: "Karen"}
	json.NewEncoder(w).Encode(user)
}

func main() {
	http.HandleFunc("/", getUser)

	r := chi.NewRouter()
	r.Get("/users/{id}", getUser)

	log.Fatal(http.ListenAndServe(":8098", nil))
}
