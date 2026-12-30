package animals

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func (s *Service) History(ctx context.Context, actor middleware.Principal, animalID uuid.UUID) (AnimalHistory, error) {
	if actor.Role != constants.RoleAdmin {
		return AnimalHistory{}, apperrors.ErrPermissionDenied
	}
	animal, err := s.Get(ctx, actor.FarmID, animalID)
	if err != nil {
		return AnimalHistory{}, err
	}
	events, err := s.repository.ListHistory(ctx, actor.FarmID, animalID)
	if err != nil {
		return AnimalHistory{}, err
	}
	summary := HistorySummary{}
	for _, event := range events {
		switch event.Kind {
		case "MILK":
			summary.MilkRecords++
		case "FEED":
			summary.FeedRecords++
		case "HERD":
			switch event.HerdKind {
			case "BIRTH":
				summary.BirthReports++
			case "DEATH":
				summary.DeathReports++
			case "INCIDENT":
				summary.IncidentReports++
			}
		}
	}
	return AnimalHistory{Animal: animal, Summary: summary, Events: events}, nil
}
