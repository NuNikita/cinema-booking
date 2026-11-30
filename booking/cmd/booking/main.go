package main

import (
	"cinema-booking/booking/internal/booking"
	"cinema-booking/booking/internal/movieclient"
	"cinema-booking/booking/internal/token"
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
		addr = ":8083"
	}

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
	if publicKeyPath == "" {
		log.Fatal("JWT_PUBLIC_KEY_PATH is required")
	}
	publicKey, err := token.LoadPublicKey(publicKeyPath)
	if err != nil {
		log.Fatalf("load public key: %v", err)
	}
	log.Print("public key loaded")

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

	movieURL := os.Getenv("MOVIE_URL")
	if movieURL == "" {
		log.Fatal("MOVIE_URL is required")
	}
	verifier := token.NewVerifier(publicKey)
	movieClient := movieclient.NewClient(movieURL)
	repo := booking.NewRepository(pool)
	service := booking.NewService(repo, movieClient)
	handler := booking.NewHandler(service)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /bookings", verifier.RequireAuth(handler.Create))
	mux.HandleFunc("GET /bookings", verifier.RequireAuth(handler.List))
	mux.HandleFunc("GET /bookings/{id}", verifier.RequireAuth(handler.GetByID))
	mux.HandleFunc("DELETE /bookings/{id}", verifier.RequireAuth(handler.Cancel))
	mux.HandleFunc("GET /sessions/{id}/booked-seats", handler.ListBookedSeats)
	mux.HandleFunc("GET /health", health)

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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown HTTP server: %v", err)
		return
	}
	log.Print("HTTP server stopped")
}
