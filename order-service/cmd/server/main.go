package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/MatveySotnikov/order-service/internal/middleware"
	"github.com/MatveySotnikov/order-service/internal/order"
)

func main() {
	userServiceAddr := os.Getenv("USER_SERVICE_URL")

	if userServiceAddr == "" {
		userServiceAddr = "http://localhost:8081"
		log.Println("USER_SERVICE_URL not set, using default:", userServiceAddr)
	} else {
		log.Println("Using user-service address from env:", userServiceAddr)
	}

	repo := order.NewRepo()

	client := order.NewUserServiceClient(userServiceAddr)
	handler := order.NewHandler(repo, client)

	mux := http.NewServeMux()
	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/full") {
			handler.GetOrderWithUser(w, r)
			return
		}
		handler.GetOrderByID(w, r)
	})

	wrappedMux := middleware.Logging(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Println("order-service started on :" + port)
	if err := http.ListenAndServe(":"+port, wrappedMux); err != nil {
		log.Fatal(err)
	}
}
