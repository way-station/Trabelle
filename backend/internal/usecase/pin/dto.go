package pin

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/pin"
)

type PinDto struct {
	ID        uuid.UUID
	PlanID    uuid.UUID
	Name      string
	Latitude  float64
	Longitude float64
	Category  string
	Colour    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewPinDto(pin *domain.Pin) *PinDto {
	return &PinDto{
		ID:        pin.ID,
		PlanID:    pin.PlanID,
		Name:      pin.Name,
		Latitude:  pin.Latitude,
		Longitude: pin.Longitude,
		Category:  string(pin.Category),
		Colour:    pin.Colour,
		CreatedAt: pin.CreatedAt,
		UpdatedAt: pin.UpdatedAt,
	}
}

func NewPinDtos(pins []*domain.Pin) []*PinDto {
	dtos := make([]*PinDto, len(pins))
	for i, pin := range pins {
		dtos[i] = NewPinDto(pin)
	}
	return dtos
}
