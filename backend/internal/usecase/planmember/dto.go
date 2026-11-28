package planmember

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/planmember"
)

type PlanMemberDto struct {
	ID        uuid.UUID
	PlanID    uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
}

func NewPlanMemberDto(member *domain.PlanMember) *PlanMemberDto {
	return &PlanMemberDto{
		ID:        member.ID,
		PlanID:    member.PlanID,
		UserID:    member.UserID,
		CreatedAt: member.CreatedAt,
	}
}

func NewPlanMemberDtos(members []*domain.PlanMember) []*PlanMemberDto {
	dtos := make([]*PlanMemberDto, len(members))
	for i, member := range members {
		dtos[i] = NewPlanMemberDto(member)
	}
	return dtos
}
