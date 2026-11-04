package main

import (
	"cinema-booking/auth/internal/token"
	"cinema-booking/auth/internal/user"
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

func handlerHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
	if err != nil {
		log.Printf("encode health response: %v", err)
	}
}

func main() {

	addr := os.Getenv("HTTP_ADDR")

	if addr == "" {
		addr = ":8081"
	}

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
		return
	}

	pathPrivateJwtKey := os.Getenv("JWT_PRIVATE_KEY_PATH")

	if pathPrivateJwtKey == "" {
		log.Fatal("JWT_PRIVATE_KEY_PATH is required")
		return
	}

	pathPublicJwtKey := os.Getenv("JWT_PUBLIC_KEY_PATH")

	if pathPublicJwtKey == "" {
		log.Fatal("JWT_PUBLIC_KEY_PATH is required")
		return
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// ============================================================================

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

	privateKey, err := token.LoadPrivateKey(pathPrivateJwtKey)

	if err != nil {
		log.Printf("load private key: %v", err)
		return
	}

	log.Print("private key loaded")
	tokenLifetime := 30 * time.Minute

	publicKey, err := token.LoadPublicKey(pathPublicJwtKey)
	if err != nil {
		log.Printf("load public key: %v", err)
		return
	}

	log.Print("public key loaded")

	// ============================================================================

	verifier := token.NewVerifier(publicKey)

	manager := token.NewManager(privateKey, tokenLifetime)

	repository := user.NewRepository(pool)

	service := user.NewService(repository)

	handler := user.NewHandler(service, manager)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /me", verifier.Middleware(handler.Me))
	mux.HandleFunc("GET /health", handlerHealth)
	mux.HandleFunc("POST /register", handler.Register)
	mux.HandleFunc("POST /login", handler.Login)

	server := http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("starting HTTP server on %s", addr)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("start HTTP server: %v", err)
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
