package main

import (
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"time"
)

type ingredient struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

func routes(db *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()
	r.Use(protect)
	accounts(r, db)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if _, err := db.Exec(ctx, "SELECT n.id FROM nutrition_entries n, shopping_lists s, pantry_lots l LIMIT 0"); err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	r.Get("/api/v1/ingredients", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		rows, err := db.Query(ctx, "SELECT id,name,unit FROM ingredients WHERE name ILIKE '%' || $1 || '%' ORDER BY id LIMIT 50", r.URL.Query().Get("query"))
		if err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ingredient])
		if err != nil {
			http.Error(w, "read failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})
	return r
}
func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL required")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	s := http.Server{Addr: ":8080", Handler: routes(db), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	log.Fatal(s.ListenAndServe())
}
