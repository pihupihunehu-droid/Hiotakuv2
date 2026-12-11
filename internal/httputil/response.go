package httputil

import (
	"encoding/json"
	"net/http"
)

// WriteJSON serialises v as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		body = []byte(`{"detail":"failed to encode response"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// WriteDetail mirrors FastAPI's HTTPException body shape: {"detail": "..."}.
func WriteDetail(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]any{"detail": msg})
}

// WriteValidationError mirrors FastAPI's 422 body shape for a bad field.
func WriteValidationError(w http.ResponseWriter, locPart, field, msg, typ string) {
	WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"detail": []any{
			map[string]any{
				"type":  typ,
				"loc":   []any{locPart, field},
				"msg":   msg,
				"input": nil,
			},
		},
	})
}

// WriteMissingQuery reports a required query parameter as missing (422).
func WriteMissingQuery(w http.ResponseWriter, field string) {
	WriteValidationError(w, "query", field, "Field required", "missing")
}
