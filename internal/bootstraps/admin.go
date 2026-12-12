package bootstraps

import (
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/oasis_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"log"
)

func BootstrapAdmin(ctx context.Context, queries *oasis_db.Queries, cfg config.Bootstraps) error {
	if cfg.AdminEmain == "" || cfg.AdminPassword == "" || cfg.AdminUsername == "" || cfg.AdminHandle == "" {
		return errors.New("ADMIN_EMAIL, ADMIN_PASSWORD, ADMIN_USERNAME, and ADMIN_HANDLE must all be set for initial bootstrap!")
	}

	hashedPassword, err := util.GeneratePassword(cfg.AdminPassword)
	if err != nil {
		return err
	}

	err = queries.BootstrapAdmin(ctx, oasis_db.BootstrapAdminParams{
		Email:    util.ToPgText(&cfg.AdminEmain),
		Password: util.ToPgText(&hashedPassword),
		Username: cfg.AdminUsername,
		Handle:   cfg.AdminHandle,
	})
	if err != nil {
		return err
	}

	log.Println("Successfully bootstrapped admin user.")
	return nil
}
