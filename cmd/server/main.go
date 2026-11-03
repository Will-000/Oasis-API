package main

import (
	"Oasis-Go/internal/api"
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/api/profile"
	"Oasis-Go/internal/bootstraps"
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/postgres_db"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
)

func main() {
	defer fmt.Println("\nGo Server Shutdown...")

	fmt.Println("Go Server Initializing...")

	// DB Connection
	ctx := context.Background()
	connStr := "postgres://postgres:1111@db:5432/postgres?sslmode=disable"

	db, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	err = db.Ping(ctx)
	if err != nil {
		log.Fatalf("Failed to ping to database: %v", err)
	}

	fmt.Println("Successfully connected to database!\n")

	// SQLC Queries
	queries := postgres_db.New(db)

	// Bootstrapping
	err = bootstraps.BootstrapAdmin(ctx, queries)
	if err != nil {
		log.Fatalf("Failed to bootstrap admin: %v", err)
	}

	// Router
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		log.Fatal("JWT_Secret must have a value!")
	}
	jwtSecret := []byte(secretKey)

	jwtManager := auth.NewJWTManager(jwtSecret, config.ProfileTokenDuration)

	authService := auth.NewService(queries, jwtManager)
	authHandler := auth.NewHandler(authService, jwtSecret)

	profileService := profile.NewService(queries)
	profileHandler := profile.NewHandler(profileService, jwtSecret)

	handlers := api.RouterParams{
		Auth:    *authHandler,
		Profile: *profileHandler,
	}

	r := api.Router(secretKey, handlers)

	fmt.Println("API service running on port 8080.")

	fmt.Println(`
 ________  ________  ________  ___  ________
|\   __  \|\   __  \|\   ____\|\  \|\   ____\
\ \  \|\  \ \  \|\  \ \  \___|\ \  \ \  \___|_
 \ \  \\\  \ \   __  \ \_____  \ \  \ \_____  \
  \ \  \\\  \ \  \ \  \|____|\  \ \  \|____|\  \
   \ \_______\ \__\ \__\____\_\  \ \__\____\_\  \
    \|_______|\|__|\|__|\_________\|__|\_________\
                       \|_________|   \|_________|

    `)

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failer: %v", err)
	}
}
