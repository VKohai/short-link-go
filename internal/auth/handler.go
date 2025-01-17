package auth

import (
	"fmt"
	"go/adv-demo/configs"
	"go/adv-demo/pkg/req"
	"go/adv-demo/pkg/res"
	"net/http"
)

type AuthHandlerDeps struct {
	*configs.Config
}

type AuthHandler struct {
	ControllerName string
	Config         *configs.Config
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		ControllerName: "auth",
		Config:         deps.Config,
	}
	router.HandleFunc("POST /"+handler.ControllerName+"/login", handler.Login())
	router.HandleFunc("POST /"+handler.ControllerName+"/register", handler.Register())
}

func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}

		fmt.Println(body)

		response := AuthenticationResponse{
			Token: "Some Token",
		}
		res.Json(response, 201, w)
	}
}

func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			return
		}

		fmt.Println(body)

		response := AuthenticationResponse{
			Token: "Some Token",
		}
		res.Json(response, 201, w)
	}
}
