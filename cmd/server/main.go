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
	connStr := "postgres://postgres:1111@localhost:9876/postgres?sslmode=disable"
	db, err := pgxpool.New(ctx, connStr)

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	fmt.Println("Successfully connected to database!\n")

	queries := postgres_db.New(db)

	queries.CreateRole(ctx, postgres_db.CreateRoleParams{Name: "User"})
	queries.CreateUser(ctx, postgres_db.CreateUserParams{Name: "Brian", RoleID: 1})

	users, err := queries.ListUsers(ctx)
	if err != nil {
		log.Fatalf("Failed query users: %v", err)
	}

	for _, element := range users {
		role, err := queries.GetRole(ctx, element.RoleID)
		if err != nil {
			log.Fatalf("Failed query role: %v", err)
		}

		fmt.Printf("%v: %v\n", role.Name, element.Name)
	}
}
