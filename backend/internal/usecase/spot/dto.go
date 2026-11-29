package spot

import (
	"github.com/way-station/Trabelle/internal/domain/spot"
)

type SpotDto struct {
	PlaceID   string
	Name      string
	Address   string
	Latitude  float64
	Longitude float64
}

func NewSpotDto(spotItem *spot.Spot) *SpotDto {
	return &SpotDto{
		PlaceID:   spotItem.PlaceID.String(),
		Name:      spotItem.Name,
		Address:   spotItem.Address,
		Latitude:  spotItem.Location.Latitude,
		Longitude: spotItem.Location.Longitude,
	}
}

func NewSpotDtos(spots []*spot.Spot) []*SpotDto {
	dtos := make([]*SpotDto, len(spots))
	for i, spotItem := range spots {
		dtos[i] = NewSpotDto(spotItem)
	}
	return dtos
}
