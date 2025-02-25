package main

import (
	"fmt"
	"go/adv-demo/configs"
	"go/adv-demo/internal/auth"
	"go/adv-demo/internal/link"
	"go/adv-demo/internal/statistic"
	"go/adv-demo/pkg/db"
	"go/adv-demo/pkg/event"
	"go/adv-demo/pkg/jwt"
	"go/adv-demo/pkg/middleware"
	"net/http"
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
