package main

import (
	"Oasis-Go/internal/postgres_db"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
)

func main() {
	// time.Sleep(time.Second * 5)
	defer fmt.Println("\nGo Server Shutdown...")

	fmt.Println("Go Server Initializing...")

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

	queries := postgres_db.New(db)

	err = queries.CreateRole(ctx, postgres_db.CreateRoleParams{Name: "Admin"})
	if err != nil {
		log.Fatalf("Failed create role: %v", err)
	}

	err = queries.CreateUserBasic(ctx, postgres_db.CreateUserBasicParams{Name: "admin", RoleID: 1})
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	users, err := queries.ListUsers(ctx)
	if err != nil {
		log.Fatalf("Failed query users: %v", err)
	}

	for _, user := range users {
		role, err := queries.GetRole(ctx, user.RoleID)
		if err != nil {
			log.Fatalf("Failed query role: %v", err)
		}

		fmt.Printf("%v: %v", role.Name, user.Name)
	}
}
