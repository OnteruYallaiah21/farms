package animals

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/actors"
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
	offspring := 0
	for _, event := range events {
		switch event.Kind {
		case "MILK":
			summary.MilkRecords++
		case "FEED":
			summary.FeedRecords++
		case "OFFSPRING":
			offspring++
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
	if offspring > summary.BirthReports {
		summary.BirthReports = offspring
	}
	if err := s.attachHistoryActors(ctx, events); err != nil {
		return AnimalHistory{}, err
	}
	return AnimalHistory{Animal: animal, Summary: summary, Events: events}, nil
}

func (s *Service) attachHistoryActors(ctx context.Context, events []HistoryEvent) error {
	ids := make([]uuid.UUID, 0, len(events))
	for _, event := range events {
		if event.ActorID != nil {
			ids = append(ids, *event.ActorID)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range events {
		events[i].Actor = actors.LookupPtr(found, events[i].ActorID)
	}
	return nil
}
