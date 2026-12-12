package relationships

import (
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/oasis_db"
	"context"
	"errors"
)

type Service struct {
	queries *oasis_db.Queries
	cm      *config.ConfigManager
}

func NewService(q *oasis_db.Queries, cm *config.ConfigManager) *Service {
	return &Service{queries: q, cm: cm}
}

// User to User Services
func (s *Service) Create(ctx context.Context, params RelationshipParameters, claims auth.ProfileClaims) (*Relationship, error) {
	if !(params.SenderID.Valid || params.ReceiverID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.SenderID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	if params.SenderID == params.ReceiverID {
		return nil, errors.New("Cannot use the same sender and receiver")
	}

	rst, err := s.queries.CreateRelation(ctx, oasis_db.CreateRelationParams{
		SendProfile:    params.SenderID.Int32,
		ReceiveProfile: params.ReceiverID.Int32,
		Type:           params.Type,
		Public:         params.Public,
		Blocked:        params.Blocked,
		Metadata:       params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	relation := ToRelation(&rst)
	return &relation, nil
}

func (s *Service) Get(ctx context.Context, params RelationshipParameters, claims auth.ProfileClaims) (*[]Relationship, error) {
	var rsts []oasis_db.ProfileProfile
	var err error

	if params.SenderID.Valid && !params.ReceiverID.Valid {
		if !params.Type.Valid {
			rsts, err = s.queries.GetSenderRelations(ctx, oasis_db.GetSenderRelationsParams{
				SendProfile: params.SenderID.Int32,
				Public:      params.Public,
			})
		} else {
			rsts, err = s.queries.GetSenderRelationsByType(ctx, oasis_db.GetSenderRelationsByTypeParams{
				SendProfile: params.SenderID.Int32,
				Type:        params.Type.String,
				Public:      params.Public,
			})
		}
	} else if !params.SenderID.Valid && params.ReceiverID.Valid {
		if !params.Type.Valid {
			rsts, err = s.queries.GetReceiverRelations(ctx, oasis_db.GetReceiverRelationsParams{
				ReceiveProfile: params.ReceiverID.Int32,
				Public:         params.Public,
				Blocked:        params.Blocked,
			})
		} else {
			rsts, err = s.queries.GetReceiverRelationsByType(ctx, oasis_db.GetReceiverRelationsByTypeParams{
				ReceiveProfile: params.ReceiverID.Int32,
				Type:           params.Type.String,
				Public:         params.Public,
				Blocked:        params.Blocked,
			})
		}
	} else if params.SenderID.Valid && params.ReceiverID.Valid {
		if params.SenderID.Int32 == claims.ProfileID {
			rst, err_ := s.queries.GetSenderRelation(ctx, oasis_db.GetSenderRelationParams{
				SendProfile:    params.SenderID.Int32,
				ReceiveProfile: params.ReceiverID.Int32,
				Public:         params.Public,
			})
			rsts = append(rsts, rst)
			err = err_
		} else if params.ReceiverID.Int32 == claims.ProfileID {
			rst, err_ := s.queries.GetReceiverRelation(ctx, oasis_db.GetReceiverRelationParams{
				SendProfile:    params.SenderID.Int32,
				ReceiveProfile: params.ReceiverID.Int32,
				Public:         params.Public,
			})
			rsts = append(rsts, rst)
			err = err_
		}
	}
	if err != nil {
		return nil, err
	}

	var relations []Relationship
	for _, rst := range rsts {
		if (rst.Public == false && (rst.SendProfile != claims.ProfileID && rst.ReceiveProfile != claims.ProfileID)) || (rst.Blocked == true && claims.ProfileID != rst.ReceiveProfile) {
			continue
		}

		relations = append(relations, ToRelation(&rst))
	}

	return &relations, nil
}

func (s *Service) Update(ctx context.Context, params RelationshipParameters, claims auth.ProfileClaims) (*Relationship, error) {
	if !(params.SenderID.Valid || params.ReceiverID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.SenderID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRelation(ctx, oasis_db.UpdateRelationParams{
		SendProfile:    params.SenderID.Int32,
		ReceiveProfile: params.ReceiverID.Int32,
		Type:           params.Type,
		Metadata:       params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	relation := ToRelation(&rst)
	return &relation, nil
}

func (s *Service) UpdateBlockStatus(ctx context.Context, params RelationshipParameters, claims auth.ProfileClaims) (*Relationship, error) {
	if !(params.SenderID.Valid || params.ReceiverID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.SenderID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRelationBlockStatus(ctx, oasis_db.UpdateRelationBlockStatusParams{
		SendProfile:    params.SenderID.Int32,
		ReceiveProfile: params.ReceiverID.Int32,
		Blocked:        params.Blocked,
	})
	if err != nil {
		return nil, err
	}

	relation := ToRelation(&rst)
	return &relation, nil
}

func (s *Service) Delete(ctx context.Context, params RelationshipParameters, claims auth.ProfileClaims) error {
	if !(params.SenderID.Valid || params.ReceiverID.Valid) {
		return errors.New("Missing profile_id and collection_id")
	}

	if params.SenderID.Int32 != claims.ProfileID {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeleteRelation(ctx,
		oasis_db.DeleteRelationParams{
			SendProfile:    params.SenderID.Int32,
			ReceiveProfile: params.ReceiverID.Int32,
		},
	)
	if err != nil {
		return err
	}

	return nil
}
