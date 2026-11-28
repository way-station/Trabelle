package plan

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/plan"
)

type UseCase struct {
	repo domain.Repository
}

func New(repo domain.Repository) *UseCase {
	return &UseCase{repo: repo}
}

// CreatePlan creates a Plan and registers creatorID as its first member, so
// the creator can keep editing it under the membership-based authorization.
func (useCase *UseCase) CreatePlan(ctx context.Context, title string, creatorID uuid.UUID) (*PlanDto, error) {
	token, err := generateShareToken()
	if err != nil {
		return nil, fmt.Errorf("generate share token: %w", err)
	}

	plan := &domain.Plan{
		ID:         uuid.New(),
		Title:      title,
		ShareToken: token,
	}

	if err := useCase.repo.CreateWithCreator(ctx, plan, creatorID); err != nil {
		return nil, fmt.Errorf("create plan: %w", err)
	}
	return NewPlanDto(plan), nil
}

func (useCase *UseCase) GetPlanByShareToken(ctx context.Context, token string) (*PlanDto, error) {
	plan, err := useCase.repo.FindByShareToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return NewPlanDto(plan), nil
}

func (useCase *UseCase) ListPlansForUser(ctx context.Context, userID uuid.UUID) ([]*PlanDto, error) {
	plans, err := useCase.repo.FindByMemberID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return NewPlanDtos(plans), nil
}

// PublishPlan makes a Plan viewable without its ShareToken. The caller must
// already hold the ShareToken to publish it -- publishing is an action
// taken from within the token-gated editing flow, not a separate
// credential.
func (useCase *UseCase) PublishPlan(ctx context.Context, shareToken string) (*PlanDto, error) {
	plan, err := useCase.repo.FindByShareToken(ctx, shareToken)
	if err != nil {
		return nil, err
	}

	plan.IsPublic = true
	if err := useCase.repo.UpdateVisibility(ctx, plan); err != nil {
		return nil, fmt.Errorf("publish plan: %w", err)
	}
	return NewPlanDto(plan), nil
}

func generateShareToken() (string, error) {
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(tokenBytes), nil
}
