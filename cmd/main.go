package main

import (
	"fmt"
	"go/adv-demo/configs"
	"go/adv-demo/internal/auth"
	"net/http"
)

func main() {
	cfg := configs.LoadConfig()

	router := http.NewServeMux()
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{Config: cfg})

	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}

	fmt.Println("The server is listening on port 8081")
	err := server.ListenAndServe()
	if err != nil {
		panic(err.Error())
	}
}
