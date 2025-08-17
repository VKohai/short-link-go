package req

import (
	"net/http"

	"github.com/vkohai/short-link/pkg/res"
)

func HandleBody[T any](w *http.ResponseWriter, r *http.Request) (*T, error) {
	body, err := Decode[T](r.Body)

	if err != nil {
		res.Json("Not a JSON object", 402, *w)
		return nil, err
	}

	err = IsValid(body)
	if err != nil {
		res.Json(err.Error(), 402, *w)
		return nil, err
	}

	return &body, nil
}
