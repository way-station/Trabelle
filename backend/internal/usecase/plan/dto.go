package plan

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/plan"
)

type PlanDto struct {
	ID         uuid.UUID
	Title      string
	ShareToken string
	IsPublic   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewPlanDto(plan *domain.Plan) *PlanDto {
	return &PlanDto{
		ID:         plan.ID,
		Title:      plan.Title,
		ShareToken: plan.ShareToken,
		IsPublic:   plan.IsPublic,
		CreatedAt:  plan.CreatedAt,
		UpdatedAt:  plan.UpdatedAt,
	}
}

func NewPlanDtos(plans []*domain.Plan) []*PlanDto {
	dtos := make([]*PlanDto, len(plans))
	for i, plan := range plans {
		dtos[i] = NewPlanDto(plan)
	}
	return dtos
}
