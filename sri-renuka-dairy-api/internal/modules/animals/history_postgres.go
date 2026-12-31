package animals

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/platform/database"
)

func (r *PostgresRepository) NextAnimalNo(ctx context.Context, farmID uuid.UUID, species string) (string, error) {
	var seq int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		INSERT INTO animal_number_sequences (farm_id, species, next_value)
		VALUES ($1, $2, 1)
		ON CONFLICT (farm_id, species) DO UPDATE
		SET next_value = animal_number_sequences.next_value + 1,
		    updated_at = NOW()
		RETURNING next_value
	`, farmID, species).Scan(&seq); err != nil {
		return "", fmt.Errorf("allocate animal number: %w", err)
	}
	return FormatAnimalNo(species, seq), nil
}

func (r *PostgresRepository) ListHistory(ctx context.Context, farmID, animalID uuid.UUID) ([]HistoryEvent, error) {
	animal, err := r.GetAnimal(ctx, farmID, animalID)
	if err != nil {
		return nil, err
	}
	events := []HistoryEvent{registrationHistoryEvent(ctx, r, farmID, animal)}

	milkRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT farm_date, session, status, COALESCE(quantity_litres::text, ''), COALESCE(fat_percent::text, ''),
			COALESCE(submitted_at, milking_started_at, created_at)
		FROM milk_entries
		WHERE farm_id = $1 AND animal_id = $2
		ORDER BY farm_date, session
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list milk history: %w", err)
	}
	defer milkRows.Close()
	for milkRows.Next() {
		var farmDate time.Time
		var session, status, quantity, fat string
		var occurred time.Time
		if err := milkRows.Scan(&farmDate, &session, &status, &quantity, &fat, &occurred); err != nil {
			return nil, err
		}
		detail := session + " milking " + status
		if quantity != "" {
			detail = fmt.Sprintf("%s milk %s L", session, quantity)
			if fat != "" {
				detail += ", fat " + fat + "%"
			}
		}
		events = append(events, HistoryEvent{
			Kind:       "MILK",
			Title:      "Milk record",
			Detail:     detail,
			FarmDate:   &farmDate,
			OccurredAt: occurred,
		})
	}
	if err := milkRows.Err(); err != nil {
		return nil, err
	}

	feedRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT farm_date, session, feed_name, quantity_kg::text, submitted_at
		FROM feed_entries
		WHERE farm_id = $1 AND animal_id = $2
		ORDER BY farm_date, session
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list feed history: %w", err)
	}
	defer feedRows.Close()
	for feedRows.Next() {
		var farmDate time.Time
		var session, name, quantity string
		var occurred time.Time
		if err := feedRows.Scan(&farmDate, &session, &name, &quantity, &occurred); err != nil {
			return nil, err
		}
		events = append(events, HistoryEvent{
			Kind:       "FEED",
			Title:      "Feed record",
			Detail:     fmt.Sprintf("%s %s %s kg", session, name, quantity),
			FarmDate:   &farmDate,
			OccurredAt: occurred,
		})
	}
	if err := feedRows.Err(); err != nil {
		return nil, err
	}

	offspringRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, animal_no, name, COALESCE(dob, arrival_date), created_by, created_at
		FROM animals
		WHERE farm_id = $1 AND dam_id = $2
		ORDER BY created_at
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list offspring history: %w", err)
	}
	defer offspringRows.Close()
	for offspringRows.Next() {
		var calfID uuid.UUID
		var animalNo string
		var name *string
		var actorID *uuid.UUID
		var farmDate, occurred time.Time
		if err := offspringRows.Scan(&calfID, &animalNo, &name, &farmDate, &actorID, &occurred); err != nil {
			return nil, err
		}
		detail := animalNo
		if name != nil && *name != "" {
			detail += " · " + *name
		}
		bornOn := farmDate
		events = append(events, HistoryEvent{
			Kind:     "OFFSPRING",
			Title:    "Calf registered",
			Detail:   detail,
			FarmDate: &bornOn,
			ActorID:  actorID,
			RelatedAnimal: &HistoryRelatedAnimal{
				ID:       calfID,
				AnimalNo: animalNo,
				Name:     name,
			},
			OccurredAt: occurred,
		})
	}
	if err := offspringRows.Err(); err != nil {
		return nil, err
	}

	herdRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT kind, notes, farm_date, reported_by, reported_at
		FROM herd_reports
		WHERE farm_id = $1 AND (
			animal_id = $2
			OR (kind = 'BIRTH' AND animal_id IN (
				SELECT id FROM animals WHERE farm_id = $1 AND dam_id = $2
			))
			OR (kind = 'BIRTH' AND calf_id IN (
				SELECT id FROM animals WHERE farm_id = $1 AND dam_id = $2
			))
		)
		ORDER BY reported_at
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list herd history: %w", err)
	}
	defer herdRows.Close()
	for herdRows.Next() {
		var kind, notes string
		var actorID uuid.UUID
		var farmDate, occurred time.Time
		if err := herdRows.Scan(&kind, &notes, &farmDate, &actorID, &occurred); err != nil {
			return nil, err
		}
		reporter := actorID
		events = append(events, HistoryEvent{
			Kind:       "HERD",
			HerdKind:   kind,
			Title:      herdReportHistoryTitle(kind),
			Detail:     notes,
			FarmDate:   &farmDate,
			ActorID:    &reporter,
			OccurredAt: occurred,
		})
	}
	if err := herdRows.Err(); err != nil {
		return nil, err
	}

	changeRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT kind, reason, status, created_at
		FROM animal_change_requests
		WHERE farm_id = $1 AND animal_id = $2
		ORDER BY created_at
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list correction history: %w", err)
	}
	defer changeRows.Close()
	for changeRows.Next() {
		var kind, reason, status string
		var occurred time.Time
		if err := changeRows.Scan(&kind, &reason, &status, &occurred); err != nil {
			return nil, err
		}
		events = append(events, HistoryEvent{
			Kind:       "CORRECTION",
			Title:      "Correction " + status,
			Detail:     reason,
			OccurredAt: occurred,
		})
	}
	if err := changeRows.Err(); err != nil {
		return nil, err
	}

	auditRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT action, COALESCE(reason, ''), created_at
		FROM audit_logs
		WHERE farm_id = $1 AND resource_type = 'animal' AND resource_id = $2 AND action <> 'register_animal'
		ORDER BY created_at
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list audit history: %w", err)
	}
	defer auditRows.Close()
	for auditRows.Next() {
		var action, reason string
		var occurred time.Time
		if err := auditRows.Scan(&action, &reason, &occurred); err != nil {
			return nil, err
		}
		detail := reason
		if detail == "" {
			detail = action
		}
		events = append(events, HistoryEvent{
			Kind:       "STATUS",
			Title:      auditHistoryTitle(action),
			Detail:     detail,
			OccurredAt: occurred,
		})
	}
	if err := auditRows.Err(); err != nil {
		return nil, err
	}

	sort.SliceStable(events, func(i, j int) bool {
		return events[i].OccurredAt.After(events[j].OccurredAt)
	})
	return events, nil
}

func registrationHistoryEvent(ctx context.Context, r *PostgresRepository, farmID uuid.UUID, animal Animal) HistoryEvent {
	event := HistoryEvent{
		Kind:       "REGISTERED",
		Title:      "Animal registered",
		Detail:     fmt.Sprintf("%s arrived on %s", animal.AnimalNo, animal.ArrivalDate.Format("2006-01-02")),
		FarmDate:   &animal.ArrivalDate,
		ActorID:    animal.CreatedBy,
		OccurredAt: animal.CreatedAt,
	}
	if animal.Origin != "BORN_HERE" {
		return event
	}
	event.Title = "Born on farm"
	event.Detail = fmt.Sprintf("%s born on %s", animal.AnimalNo, animal.ArrivalDate.Format("2006-01-02"))
	if animal.DamID == nil {
		return event
	}
	dam, err := r.GetAnimal(ctx, farmID, *animal.DamID)
	if err != nil {
		return event
	}
	event.RelatedAnimal = &HistoryRelatedAnimal{
		ID:       dam.ID,
		AnimalNo: dam.AnimalNo,
		Name:     dam.Name,
	}
	detail := fmt.Sprintf("Born to %s", dam.AnimalNo)
	if dam.Name != nil && *dam.Name != "" {
		detail += " · " + *dam.Name
	}
	event.Detail = detail
	return event
}

func auditHistoryTitle(action string) string {
	switch action {
	case "update_animal":
		return "Animal details updated"
	case "update_animal_status":
		return "Status updated"
	default:
		return action
	}
}

func herdReportHistoryTitle(kind string) string {
	switch kind {
	case "BIRTH":
		return "Birth reported"
	case "DEATH":
		return "Death reported"
	case "INCIDENT":
		return "Incident reported"
	default:
		return kind + " report"
	}
}
