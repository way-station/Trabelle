package plan

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, plan *Plan) error
	// CreateWithCreator atomically creates plan and registers creatorID as
	// its first member.
	CreateWithCreator(ctx context.Context, plan *Plan, creatorID uuid.UUID) error
	FindByShareToken(ctx context.Context, shareToken string) (*Plan, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Plan, error)
	FindByMemberID(ctx context.Context, userID uuid.UUID) ([]*Plan, error)
	UpdateVisibility(ctx context.Context, plan *Plan) error
}
