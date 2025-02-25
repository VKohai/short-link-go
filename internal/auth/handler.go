package auth

import (
	"go/adv-demo/configs"
	"go/adv-demo/pkg/req"
	"go/adv-demo/pkg/res"
	"net/http"
)

type AuthHandlerDeps struct {
	*configs.Config
	*Service
}

type AuthHandler struct {
	*configs.Config
	*Service
	ControllerName string
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		ControllerName: "auth",
		Config:         deps.Config,
		Service:        deps.Service,
	}
	router.Handle("POST /"+handler.ControllerName+"/login", handler.Login())
	router.HandleFunc("POST /"+handler.ControllerName+"/register", handler.Register())
}

func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}

		token, err := handler.Service.Login(body.Email, body.Password)
		if err != nil {
			res.Json(err.Error(), 404, w)
			return
		}

		response := AuthenticationResponse{
			Token: token,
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

		token, err := handler.Service.Register(body.Name, body.Email, body.Password)
		if err != nil {
			res.Json(err.Error(), 404, w)
			return
		}

		response := AuthenticationResponse{
			Token: token,
		}
		res.Json(response, 201, w)
	}
}
