package statistic

import (
	"net/http"
	"time"

	"github.com/vkohai/short-link/pkg/res"
)

type HadnlerDeps struct {
	Repos *Repository
}

type Handler struct {
	controllerName string
	repos          *Repository
}

func NewHandler(router *http.ServeMux, deps HadnlerDeps) *Handler {
	handler := Handler{controllerName: "stats", repos: deps.Repos}

	router.HandleFunc("GET /"+handler.controllerName, handler.Get())

	return &handler
}

func (h *Handler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		from, err := time.Parse("2006-01-02", query.Get("from"))
		if err != nil {
			http.Error(w, "Wrong format of \"from\" query or it does not exist", http.StatusBadRequest)
			return
		}

		to, err := time.Parse("2006-01-02", query.Get("from"))
		if err != nil {
			http.Error(w, "Wrong format of \"to\" query or it does not exist", http.StatusBadRequest)
			return
		}

		by := query.Get("by")
		if by != GroupByMonth && by != GroupByDay {
			http.Error(w, "\"by\" query must have day or month value", http.StatusBadRequest)
			return
		}

		res.Json(h.repos.Get(from, to, by), 200, w)
	}
}
