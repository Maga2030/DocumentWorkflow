// Package httpx — общие HTTP-помощники: JSON, единый формат ошибок.
package httpx

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"docflow/internal/apperr"
)

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("encode response:", err)
	}
}

// WriteError — единая точка превращения ошибок в ответ:
// {"error": {"code": "...", "message": "..."}}.
func WriteError(w http.ResponseWriter, err error) {
	status, code, msg := http.StatusInternalServerError, "internal_error", "internal server error"
	if e, ok := apperr.As(err); ok {
		msg = e.Msg
		switch e.Kind {
		case apperr.KindValidation:
			status, code = http.StatusBadRequest, "validation_error"
		case apperr.KindUnauthorized:
			status, code = http.StatusUnauthorized, "unauthorized"
		case apperr.KindForbidden:
			status, code = http.StatusForbidden, "forbidden"
		case apperr.KindNotFound:
			status, code = http.StatusNotFound, "not_found"
		case apperr.KindConflict:
			status, code = http.StatusConflict, "conflict"
		}
	} else {
		log.Println("internal error:", err) // детали только в лог
	}
	var b errorBody
	b.Error.Code, b.Error.Message = code, msg
	WriteJSON(w, status, b)
}

// Handler — обработчик, возвращающий ошибку; Wrap делает из него http.HandlerFunc.
type Handler func(http.ResponseWriter, *http.Request) error

func Wrap(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			WriteError(w, err)
		}
	}
}

// DecodeJSON читает тело запроса; неизвестные поля и мусор отклоняются.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.Validation("некорректный JSON в теле запроса")
	}
	return nil
}

func PathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.Validation(name + ": ожидается положительное число")
	}
	return id, nil
}
