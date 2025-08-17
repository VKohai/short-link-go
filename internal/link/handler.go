package link

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/vkohai/short-link/configs"
	"github.com/vkohai/short-link/pkg/event"
	"github.com/vkohai/short-link/pkg/jwt"
	"github.com/vkohai/short-link/pkg/middleware"
	"github.com/vkohai/short-link/pkg/req"
	"github.com/vkohai/short-link/pkg/res"

	"gorm.io/gorm"
)

type LinkHandlerDeps struct {
	Config   *configs.Config
	Repos    *LinkRepository
	EventBus *event.EventBus
}

type LinkHandler struct {
	controllerName string
	repos          *LinkRepository
	eventBus       *event.EventBus
}

func NewLinkHandler(router *http.ServeMux, deps LinkHandlerDeps) {
	handler := &LinkHandler{
		controllerName: "link",
		repos:          deps.Repos,
		eventBus:       deps.EventBus,
	}

	router.HandleFunc("GET /{hash}", handler.GoTo())
	router.HandleFunc("POST /"+handler.controllerName, handler.Create())
	router.HandleFunc("DELETE /"+handler.controllerName+"/{id}", handler.Delete())

	// Authed
	router.Handle("GET /"+handler.controllerName, middleware.Authorize(handler.GetAll(), deps.Config))
	router.Handle("PATCH /"+handler.controllerName+"/{id}", middleware.Authorize(handler.Update(), deps.Config))
}

func (handler *LinkHandler) GoTo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hash := r.PathValue("hash")
		entity, err := handler.repos.GetByHash(hash)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
		}

		go handler.eventBus.Publish(event.Event{
			Type: event.LinkVisistedEvent,
			Data: entity.ID,
		})
		http.Redirect(w, r, entity.Url, http.StatusTemporaryRedirect)
	}
}

func (handler *LinkHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LinkCreateRequest](&w, r)
		if err != nil {
			return
		}

		link := NewLink(body.Url)
		CheckIdenticalHash(handler, link)

		entity, err := handler.repos.Create(link)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res.Json(entity, http.StatusCreated, w)
	}
}

func CheckIdenticalHash(handler *LinkHandler, link *Link) {
	for {
		existing, _ := handler.repos.GetByHash(link.Hash)
		if existing == nil {
			break
		}
		link.GenerateHash()
	}
}

func (handler *LinkHandler) Update() http.HandlerFunc {
	getPayload := func(ctx context.Context) *jwt.Payload {
		return &jwt.Payload{
			Email:     ctx.Value(middleware.EmailCtxKey).(string),
			ExpiresAt: ctx.Value(middleware.ExpiresAtCtxKey).(time.Time),
		}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		payload := getPayload(r.Context())
		fmt.Println(payload)

		body, err := req.HandleBody[LinkUpdateRequest](&w, r)
		if err != nil {
			return
		}

		id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		entity, err := handler.repos.Update(&Link{
			Model: gorm.Model{ID: uint(id)},
			Url:   body.Url,
			Hash:  body.Hash,
		})

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res.Json(entity, http.StatusCreated, w)
	}
}

func (handler *LinkHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		entity, err := handler.repos.Delete(uint(id))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
		}
		res.Json(entity, 200, w)
	}
}

func (handler *LinkHandler) GetAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			limit = 10
		}

		offset, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			offset = 0
		}
		links, count := handler.repos.GetAll(limit, offset)
		response := GetAllLinksResponse{
			Links: links,
			Count: count,
		}

		res.Json(response, 200, w)
	}
}
