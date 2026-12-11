package httputil

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// QueryInt parses an integer query parameter, falling back to def when the
// parameter is absent. On a parse failure it writes a 422 and returns ok=false.
func QueryInt(w http.ResponseWriter, r *http.Request, name string, def int) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		WriteValidationError(w, "query", name, "Input should be a valid integer", "int_parsing")
		return def, false
	}
	return n, true
}

// QueryIntPtr is like QueryInt but distinguishes absent parameters.
func QueryIntPtr(w http.ResponseWriter, r *http.Request, name string) (*int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		WriteValidationError(w, "query", name, "Input should be a valid integer", "int_parsing")
		return nil, false
	}
	return &n, true
}

// QueryBool parses a boolean query parameter (true/false/1/0/yes/no/on/off).
func QueryBool(w http.ResponseWriter, r *http.Request, name string, def bool) (bool, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		switch raw {
		case "yes", "on":
			return true, true
		case "no", "off":
			return false, true
		}
		WriteValidationError(w, "query", name, "Input should be a valid boolean", "bool_parsing")
		return def, false
	}
	return b, true
}

// RequiredQuery returns the value of a required query parameter, writing a
// 422 response and ok=false when it is absent.
func RequiredQuery(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	v := r.URL.Query().Get(name)
	if _, present := r.URL.Query()[name]; !present {
		WriteMissingQuery(w, name)
		return "", false
	}
	return v, true
}

// DecodeBody decodes a JSON request body into v. On failure it writes a 422.
func DecodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		WriteValidationError(w, "body", "", "Invalid JSON body", "json_invalid")
		return false
	}
	return true
}
