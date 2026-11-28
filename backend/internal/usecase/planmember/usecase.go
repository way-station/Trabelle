package planmember

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/planmember"
)

type UseCase struct {
	repo domain.Repository
}

func New(repo domain.Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (useCase *UseCase) AddMember(ctx context.Context, planID, userID uuid.UUID) (*PlanMemberDto, error) {
	member := &domain.PlanMember{
		ID:     uuid.New(),
		PlanID: planID,
		UserID: userID,
	}
	if err := useCase.repo.Create(ctx, member); err != nil {
		return nil, fmt.Errorf("add plan member: %w", err)
	}
	return NewPlanMemberDto(member), nil
}

func (useCase *UseCase) ListMembers(ctx context.Context, planID uuid.UUID) ([]*PlanMemberDto, error) {
	members, err := useCase.repo.FindByPlanID(ctx, planID)
	if err != nil {
		return nil, err
	}
	return NewPlanMemberDtos(members), nil
}

// IsMember reports whether userID is a member of planID.
func (useCase *UseCase) IsMember(ctx context.Context, planID, userID uuid.UUID) (bool, error) {
	isMember, err := useCase.repo.Exists(ctx, planID, userID)
	if err != nil {
		return false, fmt.Errorf("check plan membership: %w", err)
	}
	return isMember, nil
}

func (useCase *UseCase) RemoveMember(ctx context.Context, planID, userID uuid.UUID) error {
	if err := useCase.repo.Delete(ctx, planID, userID); err != nil {
		return fmt.Errorf("remove plan member: %w", err)
	}
	return nil
}
