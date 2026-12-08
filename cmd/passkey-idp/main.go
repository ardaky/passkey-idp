package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ardaky/passkey-idp/internal/httpapi"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// Veritabanı adresi ortam değişkeninden gelir; yoksa docker-compose.yml'deki
	// geliştirme veritabanına bağlanırız.
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://idp:idp@localhost:5432/idp"
	}

	// Havuz (pool): açık bağlantıları saklar, her istek birini ödünç alıp geri verir.
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("veritabanı adresi okunamadı: %v", err)
	}
	defer pool.Close()

	// pgxpool.New bağlantıyı hemen denemez; veritabanına ulaşılıyor mu diye
	// açılışta bir kez sorarız. En fazla 5 saniye bekleriz.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)
	}
	log.Println("veritabanına bağlanıldı")

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(pool),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("passkey-idp %s adresinde dinliyor", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
