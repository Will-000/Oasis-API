package main

import (
	"Oasis-Go/internal/api"
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/api/profile"
	"Oasis-Go/internal/api/role"
	"Oasis-Go/internal/bootstraps"
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/oasis_db"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
)

func main() {
	defer fmt.Println("\nGo Server Shutdown...")

	fmt.Println("Go Server Initializing...")

	// DB Connection
	ctx := context.Background()
	connStr := "postgres://postgres:1111@oasis-postgres:5432/oasis-postgres?sslmode=disable"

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
	queries := oasis_db.New(db)

	// Config
	configManager, err := config.NewConfigManager("././config.json")
	if err != nil {
		log.Fatalf("Config Error: %v", err)
	}

	// Bootstrapping
	bootstrapCfg := configManager.GetBootstraps()
	err = bootstraps.BootstrapAdmin(ctx, queries, bootstrapCfg)
	if err != nil {
		log.Fatalf("Failed to bootstrap admin: %v", err)
	}

	// Router
	if bootstrapCfg.JWTSecret == "" {
		log.Fatal("JWT_Secret must have a value.")
	}
	jwtSecret := []byte(bootstrapCfg.JWTSecret)
	jwtManager := auth.NewJWTManager(jwtSecret, configManager.GetTokens().ProfileToken.Duration)

	authService := auth.NewService(queries, jwtManager, configManager)
	authHandler := auth.NewHandler(authService, jwtSecret)

	profileService := profile.NewService(queries, configManager)
	profileHandler := profile.NewHandler(profileService, jwtSecret)

	roleService := role.NewService(queries, configManager)
	roleHandler := role.NewHandler(roleService, jwtSecret)

	handlers := api.RouterParams{
		Auth:    *authHandler,
		Profile: *profileHandler,
		Role:    *roleHandler,
	}

	r := api.Router(handlers)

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
