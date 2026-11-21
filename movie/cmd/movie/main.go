package main

import (
	"cinema-booking/movie/internal/hall"
	"cinema-booking/movie/internal/movie"
	"cinema-booking/movie/internal/session"
	"cinema-booking/movie/internal/token"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func health(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
	if err != nil {
		log.Printf("health handler: %v", err)
	}
}

func main() {
	addr := os.Getenv("HTTP_ADDR")

	if addr == "" {
		addr = ":8082"
	}

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
		return
	}

	publicJwtPath := os.Getenv("JWT_PUBLIC_KEY_PATH")

	if publicJwtPath == "" {
		log.Fatal("JWT_PUBLIC_KEY_PATH is required")
		return
	}

	publicKey, err := token.LoadPublicKey(publicJwtPath)

	if err != nil {
		log.Fatalf("load public key: %v", err)
	}

	log.Printf("public key loaded")

	// ==============================================================================

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)

	err = pool.Ping(pingCtx)
	cancelPing()

	if err != nil {
		log.Printf("connect to database: %v", err)
		return
	}

	log.Print("database connected")

	// ==============================================================================
	v := token.NewVerifier(publicKey)

	movRep := movie.NewRepository(pool)
	movServ := movie.NewService(movRep)
	movHand := movie.NewHandler(movServ)

	hallRep := hall.NewRepository(pool)
	hallServ := hall.NewService(hallRep)
	hallHand := hall.NewHandler(hallServ)

	sessionRep := session.NewRepository(pool)
	sessionServ := session.NewService(sessionRep)
	sessionHand := session.NewHandler(sessionServ)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)

	mux.HandleFunc("PUT /movies/{id}", v.RequireAdmin(movHand.Update))
	mux.HandleFunc("DELETE /movies/{id}", v.RequireAdmin(movHand.Delete))
	mux.HandleFunc("POST /movies", v.RequireAdmin(movHand.Create))
	mux.HandleFunc("GET /movies/{id}", movHand.GetByID)
	mux.HandleFunc("GET /movies", movHand.List)

	mux.HandleFunc("POST /halls", v.RequireAdmin(hallHand.Create))
	mux.HandleFunc("GET /halls/{id}", hallHand.GetHallByID)
	mux.HandleFunc("GET /halls", hallHand.ListHalls)
	mux.HandleFunc("GET /halls/{id}/seats", hallHand.ListSeats)

	mux.HandleFunc("POST /sessions", v.RequireAdmin(sessionHand.Create))
	mux.HandleFunc("PUT /sessions/{id}", v.RequireAdmin(sessionHand.Update))
	mux.HandleFunc("DELETE /sessions/{id}", v.RequireAdmin(sessionHand.Delete))
	mux.HandleFunc("GET /admin/sessions", v.RequireAdmin(sessionHand.AdminList))
	mux.HandleFunc("POST /sessions/{id}/publish", v.RequireAdmin(sessionHand.Publish))
	mux.HandleFunc("GET /sessions", sessionHand.List)
	mux.HandleFunc("GET /sessions/{id}", sessionHand.GetByID)
	mux.HandleFunc("GET /sessions/{id}/seats", sessionHand.ListSeats)
	mux.HandleFunc("GET /admin/sessions/{id}", v.RequireAdmin(sessionHand.AdminGetByID))

	server := http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("starting HTTP server on %s", addr)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("start server: %v", err)
		}
	}()

	<-ctx.Done()

	shutDownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := server.Shutdown(shutDownCtx); err != nil {
		log.Printf("shutdown HTTP server: %v", err)
		return
	}
	log.Print("HTTP server stopped")
}
