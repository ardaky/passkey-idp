// Package httpapi, kimlik sunucusunun HTTP uçlarını tanımlar.
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// server, handler'ların ortak ihtiyaçlarını (şimdilik veritabanı havuzu) taşır.
type server struct {
	db *pgxpool.Pool
}

// NewRouter, sunucunun bütün uçlarını tek bir handler'da toplar.
func NewRouter(db *pgxpool.Pool) http.Handler {
	s := &server{db: db}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /healthz/db", s.dbHealth)
	return mux
}

// health, sunucunun ayakta olduğunu söyler. Docker ve CI bu uca bakarak
// sunucunun hazır olup olmadığını anlar.
func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// dbHealth, veritabanına o an ulaşılabiliyor mu diye bakar.
func (s *server) dbHealth(w http.ResponseWriter, r *http.Request) {
	// İsteğin kendi context'inden türetilir: istemci bağlantıyı keserse ya da
	// 2 saniye geçerse Ping beklemeyi bırakır.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"db": "erişilemiyor"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"db": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
