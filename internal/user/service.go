package user

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"fmt"
)

type CreateUserRequest struct {
	Name     string
	RoleID   *int32
	Email    *string
	Phone    *string
	Profile  *string
	Bio      *string
	Password *string
	Metadata []byte
}

type UpdateUserRequest struct {
	ID       int32
	Profile  *string
	Bio      *string
	Metadata []byte
}

type UserConnectionRequest struct {
	AID      int32
	BID      int32
	Type     *string
	Metadata []byte
}

type UserMediaStateRequest struct {
	UserID   int32    `json:"user_id"`
	MediaID  int32    `json:"media_id"`
	Viewed   *int32   `json:"viewed"`
	Progress *float64 `json:"progress"`
	Like     *bool    `json:"like"`
	Dislike  *bool    `json:"dislike"`
	Favorite *bool    `json:"favorite"`
	Metadata []byte   `json:"metadata"`
}

type UserCollectionStateRequest struct {
	UserID       int32    `json:"user_id"`
	CollectionID int32    `json:"collection_id"`
	Viewed       *int32   `json:"viewed"`
	Progress     *float64 `json:"progress"`
	Like         *bool    `json:"like"`
	Dislike      *bool    `json:"dislike"`
	Favorite     *bool    `json:"favorite"`
	Metadata     []byte   `json:"metadata"`
}

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// Role Services
func (s *Service) CreateRoleBasic(ctx context.Context, name string) (*PublicRole, error) {
	rst, error := s.queries.CreateRoleBasic(ctx, name)
	if error != nil {
		return nil, error
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) CreateRole(ctx context.Context, name string, metadata []byte) (*PublicRole, error) {
	rst, error := s.queries.CreateRole(ctx, postgres_db.CreateRoleParams{Name: name, Metadata: metadata})
	if error != nil {
		return nil, error
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) GetRole(ctx context.Context, id int32) (*PublicRole, error) {
	rst, error := s.queries.GetRole(ctx, id)
	if error != nil {
		return nil, error
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) GetRoles(ctx context.Context) (*[]PublicRole, error) {
	rsts, error := s.queries.ListRoles(ctx)
	if error != nil {
		return nil, error
	}

	var users []PublicRole
	for _, rst := range rsts {
		users = append(users, ToPublicRole(&rst))
	}

	return &users, nil
}

func (s *Service) UpdateRole(ctx context.Context, id int32, name string, metadata []byte) (*PublicRole, error) {
	rst, error := s.queries.UpdateRole(ctx, postgres_db.UpdateRoleParams{Name: util.ToPgText(&name), Metadata: metadata})
	if error != nil {
		return nil, error
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) DeleteRole(ctx context.Context, id int32) error {
	error := s.queries.DeleteRole(ctx, id)
	if error != nil {
		return error
	}

	return nil
}

// User Services
func (s *Service) CreateUserBasic(ctx context.Context, name string) (*PublicUserProfile, error) {
	rst, error := s.queries.CreateUserBasic(ctx, name)
	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) CreateUser(ctx context.Context, params CreateUserRequest) (*PublicUserProfile, error) {
	password, error := util.GeneratePassword(*params.Password)
	if error != nil {
		return nil, error
	}

	dbParams := postgres_db.CreateUserParams{
		Name:     params.Name,
		RoleID:   util.ToPgInt4(params.RoleID),
		Email:    util.ToPgText(params.Email),
		Phone:    util.ToPgText(params.Phone),
		Profile:  util.ToPgText(params.Profile),
		Bio:      util.ToPgText(params.Bio),
		Password: util.ToPgText(&password),
		Metadata: params.Metadata,
	}

	rst, error := s.queries.CreateUser(ctx, dbParams)
	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}
	if error != nil {
		return nil, error
	}

	return &user, nil
}

func (s *Service) GetUser(ctx context.Context, id int32, deleted bool) (*PublicUserProfile, error) {
	var user PublicUserProfile
	var error error

	if deleted {
		rst, err := s.queries.GetUser(ctx, id)
		user = PublicUserProfile{
			ID:       rst.ID,
			Name:     rst.Name,
			Created:  rst.Created.Time,
			Modified: rst.Modified.Time,
			Metadata: rst.Metadata,
			Profile:  &rst.Profile.String,
			Bio:      &rst.Bio.String,
			RoleID:   &rst.RoleID.Int32,
		}
		error = err
	} else {
		rst, err := s.queries.GetAnyUser(ctx, id)
		user = PublicUserProfile{
			ID:       rst.ID,
			Name:     rst.Name,
			Created:  rst.Created.Time,
			Modified: rst.Modified.Time,
			Metadata: rst.Metadata,
			Deleted:  &rst.Deleted.Time,
			Profile:  &rst.Profile.String,
			Bio:      &rst.Bio.String,
			RoleID:   &rst.RoleID.Int32,
		}
		error = err
	}

	if error != nil {
		return nil, error
	}

	return &user, nil
}

func (s *Service) GetAllUsers(ctx context.Context, deleted bool) (*[]PublicUserProfile, error) {
	var users []PublicUserProfile

	if deleted {
		rsts, error := s.queries.ListUsers(ctx)
		for _, rst := range rsts {
			users = append(users, PublicUserProfile{
				ID:       rst.ID,
				Name:     rst.Name,
				Created:  rst.Created.Time,
				Modified: rst.Modified.Time,
				Metadata: rst.Metadata,
				Profile:  &rst.Profile.String,
				Bio:      &rst.Bio.String,
				RoleID:   &rst.RoleID.Int32,
			})
		}
		if error != nil {
			return nil, error
		}
	} else {
		rsts, error := s.queries.ListAllUsers(ctx)
		for _, rst := range rsts {
			users = append(users, PublicUserProfile{
				ID:       rst.ID,
				Name:     rst.Name,
				Created:  rst.Created.Time,
				Modified: rst.Modified.Time,
				Metadata: rst.Metadata,
				Deleted:  &rst.Deleted.Time,
				Profile:  &rst.Profile.String,
				Bio:      &rst.Bio.String,
				RoleID:   &rst.RoleID.Int32,
			})
		}
		if error != nil {
			return nil, error
		}
	}

	return &users, nil
}

func (s *Service) UpdateUser(ctx context.Context, params UpdateUserRequest) (*PublicUserProfile, error) {
	dbParams := postgres_db.UpdateUserParams{
		ID:       params.ID,
		Profile:  util.ToPgText(params.Profile),
		Bio:      util.ToPgText(params.Bio),
		Metadata: params.Metadata,
	}

	rst, error := s.queries.UpdateUser(ctx, dbParams)
	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
		Profile:  &rst.Profile.String,
		Bio:      &rst.Bio.String,
	}

	return &user, nil
}

func (s *Service) UpdateUserName(ctx context.Context, id int32, name string) (*PublicUserProfile, error) {
	rst, error := s.queries.UpdateUserName(ctx,
		postgres_db.UpdateUserNameParams{ID: id, Name: util.ToPgText(&name)},
	)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) UpdateUserRole(ctx context.Context, id int32, role_id int32) (*PublicUserProfile, error) {
	rst, error := s.queries.UpdateUserRole(ctx,
		postgres_db.UpdateUserRoleParams{ID: id, RoleID: util.ToPgInt4(&role_id)},
	)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) UpdateUserEmail(ctx context.Context, id int32, email string) (*PublicUserProfile, error) {
	rst, error := s.queries.UpdateUserEmail(ctx,
		postgres_db.UpdateUserEmailParams{ID: id, Email: util.ToPgText(&email)},
	)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) UpdateUserPhone(ctx context.Context, id int32, phone string) (*PublicUserProfile, error) {
	rst, error := s.queries.UpdateUserPhone(ctx,
		postgres_db.UpdateUserPhoneParams{ID: id, Phone: util.ToPgText(&phone)},
	)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) UpdateUserPassword(ctx context.Context, id int32, password string) (*PublicUserProfile, error) {
	hashedPassword, error := util.GeneratePassword(password)
	if error != nil {
		return nil, error
	}

	rst, error := s.queries.UpdateUserPassword(ctx,
		postgres_db.UpdateUserPasswordParams{ID: id, Password: util.ToPgText(&hashedPassword)},
	)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
	}

	return &user, nil
}

func (s *Service) RecoverUser(ctx context.Context, id int32) (*PublicUserProfile, error) {
	rst, error := s.queries.RecoverUser(ctx, id)

	if error != nil {
		return nil, error
	}

	user := PublicUserProfile{
		ID:       rst.ID,
		Name:     rst.Name,
		Created:  rst.Created.Time,
		Modified: rst.Modified.Time,
		Metadata: rst.Metadata,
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

// User to User Services
func (s *Service) CreateUserConnection(ctx context.Context, params UserConnectionRequest) (*PublicUserConnection, error) {
	rst, error := s.queries.CreateUserConnection(ctx, postgres_db.CreateUserConnectionParams{
		UserAID:  params.AID,
		UserBID:  params.BID,
		Type:     *params.Type,
		Metadata: params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) GetUserAConnections(ctx context.Context, a_id int32) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetUserAConnections(ctx, a_id)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserBConnections(ctx context.Context, b_id int32) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetUserBConnections(ctx, b_id)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserAConnectionsType(ctx context.Context, a_id int32, type_ string) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetUserAConnectionsByType(ctx,
		postgres_db.GetUserAConnectionsByTypeParams{UserAID: a_id, Type: type_},
	)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserBConnectionsType(ctx context.Context, b_id int32, type_ string) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetUserBConnectionsByType(ctx,
		postgres_db.GetUserBConnectionsByTypeParams{UserBID: b_id, Type: type_},
	)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUsersConnection(ctx context.Context, a_id int32, b_id int32) (*PublicUserConnection, error) {
	rst, error := s.queries.GetUsersConnection(ctx,
		postgres_db.GetUsersConnectionParams{UserAID: a_id, UserBID: b_id},
	)
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) UpdateUserConnection(ctx context.Context, params UserConnectionRequest) (*PublicUserConnection, error) {
	rst, error := s.queries.UpdateUserConnection(ctx, postgres_db.UpdateUserConnectionParams{
		UserAID:  params.AID,
		UserBID:  params.BID,
		Type:     *params.Type,
		Metadata: params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) DeleteUserConnetion(ctx context.Context, a_id int32, b_id int32) error {
	error := s.queries.DeleteUsersConnection(ctx,
		postgres_db.DeleteUsersConnectionParams{UserAID: a_id, UserBID: b_id},
	)

	if error != nil {
		return error
	}

	return nil
}

// User to Media Services
func (s *Service) CreateUserMediaStateBasic(ctx context.Context, user_id, media_id int32) (*PublicUserMediaState, error) {
	rst, error := s.queries.CreateUserMediaStateBasic(ctx, postgres_db.CreateUserMediaStateBasicParams{
		UserID:  user_id,
		MediaID: media_id,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) GetUserMediaState(ctx context.Context, user_id, media_id int32) (*PublicUserMediaState, error) {
	rst, error := s.queries.GetUserMediaState(ctx, postgres_db.GetUserMediaStateParams{
		UserID:  user_id,
		MediaID: media_id,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) GetUsersMediaState(ctx context.Context, user_id int32) (*[]PublicUserMediaState, error) {
	rsts, error := s.queries.GetUsersMediaState(ctx, user_id)
	if error != nil {
		return nil, error
	}
	var states []PublicUserMediaState
	for _, rst := range rsts {
		states = append(states, ToPublicUserMediaState(&rst))
	}
	return &states, nil
}

func (s *Service) UpsertUserMediaState(ctx context.Context, params UserMediaStateRequest) (*PublicUserMediaState, error) {
	rst, error := s.queries.UpsertUserMediaState(ctx, postgres_db.UpsertUserMediaStateParams{
		UserID:   params.UserID,
		MediaID:  params.MediaID,
		Viewed:   params.Viewed,
		Progress: params.Progress,
		Like:     params.Like,
		Dislike:  params.Dislike,
		Favorite: params.Favorite,
		Metadata: params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) UpdateUserMediaPermission(ctx context.Context, user_id, media_id int32, permission string) (*PublicUserMediaState, error) {
	if !IsValidPermission(permission) {
		return nil, errors.New(fmt.Sprintf("Invalid Permision String: %v", permission))
	}

	rst, error := s.queries.UpdateUserMediaPermission(ctx, postgres_db.UpdateUserMediaPermissionParams{
		UserID:     user_id,
		MediaID:    media_id,
		Permission: postgres_db.NullPermissions{Permissions: postgres_db.Permissions(permission), Valid: true},
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicUserMediaState(&rst)

	return &state, nil
}

func (s *Service) UpdateUserMediaOwned(ctx context.Context, user_id, media_id int32, owned bool) (*PublicUserMediaState, error) {

	rst, error := s.queries.UpdateUserMediaOwned(ctx, postgres_db.UpdateUserMediaOwnedParams{
		UserID:  user_id,
		MediaID: media_id,
		Owned:   util.ToPgBool(&owned),
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicUserMediaState(&rst)

	return &state, nil
}

func (s *Service) DeleteUserMediaState(ctx context.Context, user_id, media_id int32) error {
	var error error

	error = s.queries.DeleteUserMediaState(ctx, postgres_db.DeleteUserMediaStateParams{
		UserID:  user_id,
		MediaID: media_id,
	})
	if error != nil {
		return error
	}

	return nil
}

func (s *Service) DeleteAllUserMediaStates(ctx context.Context, user_id int32) error {
	var error error

	error = s.queries.DeleteAllUserMediaStates(ctx, user_id)
	if error != nil {
		return error
	}

	return nil
}

// User to Collection Service
func (s *Service) CreateUserCollectionStateBasic(ctx context.Context, user_id, collection_id int32) (*PublicUserCollectionState, error) {
	rst, error := s.queries.CreateUserCollectionStateBasic(ctx, postgres_db.CreateUserCollectionStateBasicParams{
		UserID:       user_id,
		CollectionID: collection_id,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) GetUserCollectionState(ctx context.Context, user_id, collection_id int32) (*PublicUserCollectionState, error) {
	rst, error := s.queries.GetUserCollectionState(ctx, postgres_db.GetUserCollectionStateParams{
		UserID:       user_id,
		CollectionID: collection_id,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) GetUsersCollectionState(ctx context.Context, user_id int32) (*[]PublicUserCollectionState, error) {
	rsts, error := s.queries.GetUsersCollectionState(ctx, user_id)
	if error != nil {
		return nil, error
	}
	var states []PublicUserCollectionState
	for _, rst := range rsts {
		states = append(states, ToPublicCollectionState(&rst))
	}
	return &states, nil
}

func (s *Service) UpsertUserCollectionState(ctx context.Context, params UserCollectionStateRequest) (*PublicUserCollectionState, error) {
	rst, error := s.queries.UpsertUserCollectionState(ctx, postgres_db.UpsertUserCollectionStateParams{
		UserID:       params.UserID,
		CollectionID: params.CollectionID,
		Viewed:       params.Viewed,
		Progress:     params.Progress,
		Like:         params.Like,
		Dislike:      params.Dislike,
		Favorite:     params.Favorite,
		Metadata:     params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) UpdateUserCollectionPermission(ctx context.Context, user_id, collection_id int32, permission string) (*PublicUserCollectionState, error) {
	if !IsValidPermission(permission) {
		return nil, errors.New(fmt.Sprintf("Invalid Permision String: %v", permission))
	}

	rst, error := s.queries.UpdateUserCollectionPermission(ctx, postgres_db.UpdateUserCollectionPermissionParams{
		UserID:       user_id,
		CollectionID: collection_id,
		Permission:   postgres_db.NullPermissions{Permissions: postgres_db.Permissions(permission), Valid: true},
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicCollectionState(&rst)

	return &state, nil
}

func (s *Service) UpdateUserCollectionOwned(ctx context.Context, user_id, collection_id int32, owned bool) (*PublicUserCollectionState, error) {

	rst, error := s.queries.UpdateUserCollectionOwned(ctx, postgres_db.UpdateUserCollectionOwnedParams{
		UserID:       user_id,
		CollectionID: collection_id,
		Owned:        util.ToPgBool(&owned),
	})
	if error != nil {
		return nil, error
	}

	state := ToPublicCollectionState(&rst)

	return &state, nil
}

func (s *Service) DeleteUserCollectionState(ctx context.Context, user_id, collection_id int32) error {
	var error error

	error = s.queries.DeleteUserCollectionState(ctx, postgres_db.DeleteUserCollectionStateParams{
		UserID:       user_id,
		CollectionID: collection_id,
	})
	if error != nil {
		return error
	}

	return nil
}

func (s *Service) DeleteAllUserCollectionStates(ctx context.Context, user_id int32) error {
	var error error

	error = s.queries.DeleteAllUserCollectionStates(ctx, user_id)
	if error != nil {
		return error
	}

	return nil
}
