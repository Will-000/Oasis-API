package user

import (
	"Oasis-Go/internal/postgres_db"
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type UpdateParams struct {
	ID       int32
	Name     *string
	RoleID   *int32
	Email    *string
	Phone    *string
	Profile  *string
	Bio      *string
	Password *string
	Metadata []byte
}

func GeneratePassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyPassword(hashedPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err != nil
}

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

func (s *Service) CreateUser(ctx context.Context, name string) (*postgres_db.User, error) {
	user, error := s.queries.CreateUser(ctx, postgres_db.CreateUserParams{Name: name})
	if error != nil {
		return nil, error
	}
	return &user, error
}

func (s *Service) GetUser(ctx context.Context, id int32, deleted bool) (*postgres_db.User, error) {
	var user postgres_db.User
	var error error

	if deleted {
		user, error = s.queries.GetUser(ctx, id)
	} else {
		user, error = s.queries.GetAnyUser(ctx, id)
	}

	if error != nil {
		return nil, error
	}

	return &user, error
}

func (s *Service) GetAllUsers(ctx context.Context, deleted bool) (*[]postgres_db.User, error) {
	var users []postgres_db.User
	var error error

	if deleted {
		users, error = s.queries.ListUsers(ctx)
	} else {
		users, error = s.queries.ListAllUsers(ctx)
	}

	if error != nil {
		return nil, error
	}

	return &users, error
}

func (s *Service) UpdateUser(ctx context.Context, params UpdateParams) (*postgres_db.User, error) {
	dbParams := postgres_db.UpdateUserParams{
		ID: params.ID,
	}

	if params.Name != nil {
		dbParams.Name = pgtype.Text{String: *params.Name, Valid: true}
	}
	if params.RoleID != nil {
		dbParams.RoleID = pgtype.Int4{Int32: *params.RoleID, Valid: true}
	}
	if params.Email != nil {
		dbParams.Email = pgtype.Text{String: *params.Email, Valid: true}
	}
	if params.Phone != nil {
		dbParams.Phone = pgtype.Text{String: *params.Phone, Valid: true}
	}
	if params.Profile != nil {
		dbParams.Profile = pgtype.Text{String: *params.Profile, Valid: true}
	}
	if params.Bio != nil {
		dbParams.Bio = pgtype.Text{String: *params.Bio, Valid: true}
	}
	if params.Password != nil {
		password, err := GeneratePassword(*params.Password)
		if err != nil {
			dbParams.Password = pgtype.Text{String: password, Valid: false}
		} else {
			dbParams.Password = pgtype.Text{String: password, Valid: true}
		}
	}
	if params.Metadata != nil {
		dbParams.Metadata = params.Metadata
	}

	user, error := s.queries.UpdateUser(ctx, dbParams)
	if error != nil {
		return nil, error
	}

	return &user, nil
}

func (s *Service) DeleteUser(ctx context.Context, id int32, fully bool) error {
	var error error

	if fully {
		error = s.queries.DeleteUser(ctx, id)
	} else {
		error = s.queries.ForceDeleteUser(ctx, id)
	}

	if error != nil {
		return error
	}

	return error
}
