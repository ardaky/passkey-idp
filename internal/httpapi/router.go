// Package httpapi, kimlik sunucusunun HTTP uçlarını tanımlar.
package httpapi

import (
	"encoding/json"
	"net/http"
)

// NewRouter, sunucunun bütün uçlarını tek bir handler'da toplar.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)
	return mux
}

// health, sunucunun ayakta olduğunu söyler. Docker ve CI bu uca bakarak
// sunucunun hazır olup olmadığını anlar.
func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
