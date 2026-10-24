package bootstraps

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func BootstrapAdmin(ctx context.Context, queries *postgres_db.Queries) error {
	name := os.Getenv("ADMIN_NAME")
	rawPassword := os.Getenv("ADMIN_PASSWORD")

	if name == "" || rawPassword == "" {
		return errors.New("ADMIN_NAME and ADMIN_PASSWORD must be set for initial bootstrap")
	}

	err := queries.BootstrapRoles(ctx)
	if err != nil {
		return err
	}

	// Should return nil if admin exists
	admin, err := queries.CheckForAdmin(ctx, name)
	if err == nil {
		if !util.VerifyPassword(admin.Password.String, rawPassword) {
			hashedPassword, err := util.GeneratePassword(rawPassword)
			if err != nil {
				return err
			}

			err = queries.ResetAdminPassword(ctx, postgres_db.ResetAdminPasswordParams{
				ID:       admin.ID,
				Password: util.ToPgText(&hashedPassword),
			})
			if err != nil {
				return err
			}

			log.Println("Admin password updated to environment variables.")
			return nil
		}

		log.Println("Admin user already exists.")
		return nil

	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	hashedPassword, err := util.GeneratePassword(rawPassword)
	if err != nil {
		return err
	}

	err = queries.BootstrapAdmin(ctx, postgres_db.BootstrapAdminParams{
		Name:     name,
		Password: util.ToPgText(&hashedPassword),
	})
	if err != nil {
		return err
	}

	log.Println("Successfully bootstrapped admin user.")
	return nil
}
