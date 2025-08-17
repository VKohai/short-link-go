package main

import (
	"fmt"
	"net/http"

	"github.com/vkohai/short-link/configs"
	"github.com/vkohai/short-link/internal/auth"
	"github.com/vkohai/short-link/internal/link"
	"github.com/vkohai/short-link/internal/statistic"
	"github.com/vkohai/short-link/pkg/db"
	"github.com/vkohai/short-link/pkg/event"
	"github.com/vkohai/short-link/pkg/jwt"
	"github.com/vkohai/short-link/pkg/middleware"
)

func main() {
	cfg := configs.LoadConfig()
	db := db.NewDb(cfg)
	jwt := jwt.NewJwt(cfg.Auth.Secret)
	router := http.NewServeMux()
	eventBus := event.NewEventBus()

	// region Repositories
	linkRepos := link.NewLinkRepos(db)
	authRepos := auth.NewAuthUserRepository(db)
	statsRepos := statistic.NewRepository(db)
	// endregion Repositories

	// region Services
	authService := auth.NewService(authRepos, jwt)
	statService := statistic.NewService(statsRepos, *eventBus)
	// endregion Services

	// region Handlers
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{Config: cfg, Service: authService})
	link.NewLinkHandler(router, link.LinkHandlerDeps{Config: cfg, Repos: linkRepos, EventBus: eventBus})
	statistic.NewHandler(router, statistic.HadnlerDeps{Repos: statsRepos})
	// endregion Hander

	// region Middlewares
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)
	// endregion Middlewares

	go statService.AddClick()
	server := http.Server{
		Addr:    ":8081",
		Handler: stack(router),
	}

	fmt.Println("The server is listening on port 8081")
	err := server.ListenAndServe()
	if err != nil {
		panic(err.Error())
	}
}
