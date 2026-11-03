package bootstraps

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"log"
	"os"
)

func BootstrapAdmin(ctx context.Context, queries *postgres_db.Queries) error {
	email := os.Getenv("ADMIN_EMAIL")
	rawPassword := os.Getenv("ADMIN_PASSWORD")
	username := os.Getenv("ADMIN_USERNAME")
	handle := os.Getenv("ADMIN_HANDLE")

	if email == "" || rawPassword == "" || username == "" || handle == "" {
		return errors.New("ADMIN_EMAIL, ADMIN_PASSWORD, ADMIN_USERNAME, and ADMIN_HANDLE must all be set for initial bootstrap!")
	}

	hashedPassword, err := util.GeneratePassword(rawPassword)
	if err != nil {
		return err
	}

	err = queries.BootstrapAdmin(ctx, postgres_db.BootstrapAdminParams{
		Email:    util.ToPgText(&email),
		Password: util.ToPgText(&hashedPassword),
		Username: username,
		Handle:   handle,
	})
	if err != nil {
		return err
	}

	log.Println("Successfully bootstrapped admin user.")
	return nil
}
