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
	events := []HistoryEvent{{
		Kind:       "REGISTERED",
		Title:      "Animal registered",
		Detail:     fmt.Sprintf("%s arrived on %s", animal.AnimalNo, animal.ArrivalDate.Format("2006-01-02")),
		FarmDate:   &animal.ArrivalDate,
		OccurredAt: animal.CreatedAt,
	}}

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

	herdRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT kind, notes, farm_date, reported_at
		FROM herd_reports
		WHERE farm_id = $1 AND animal_id = $2
		ORDER BY reported_at
	`, farmID, animalID)
	if err != nil {
		return nil, fmt.Errorf("list herd history: %w", err)
	}
	defer herdRows.Close()
	for herdRows.Next() {
		var kind, notes string
		var farmDate, occurred time.Time
		if err := herdRows.Scan(&kind, &notes, &farmDate, &occurred); err != nil {
			return nil, err
		}
		events = append(events, HistoryEvent{
			Kind:       "HERD",
			HerdKind:   kind,
			Title:      herdReportHistoryTitle(kind),
			Detail:     notes,
			FarmDate:   &farmDate,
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
			Title:      action,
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
