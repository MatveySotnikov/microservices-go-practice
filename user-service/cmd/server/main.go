package main

import (
	"log"
	"net/http"

	"github.com/MatveySotnikov/user-service/internal/middleware"
	"github.com/MatveySotnikov/user-service/internal/user"
)

func main() {
	repo := user.NewRepo()
	handler := user.NewHandler(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("/users/", handler.GetUserByID)

	wrappedMux := middleware.Logging(mux)

	addr := ":8081"
	log.Println("user-service started on", addr)

	if err := http.ListenAndServe(addr, wrappedMux); err != nil {
		log.Fatal(err)
	}
}
