package services

import (
	"context"
	"fmt"
	"time"

	"github.com/casino/backend/internal/database"
	"github.com/casino/backend/internal/models"
	"github.com/google/uuid"
)

// EventService handles event processing
type EventService struct {
	db             *database.PostgresDB
	profileService *ProfileService
}

// NewEventService creates a new event service
func NewEventService(db *database.PostgresDB, profileService *ProfileService) *EventService {
	return &EventService{
		db:             db,
		profileService: profileService,
	}
}

// ProcessEvent processes a user event
func (s *EventService) ProcessEvent(ctx context.Context, event models.EventRequest) error {
	// Parse user ID
	userID, err := uuid.Parse(event.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	// Ensure user exists
	_, err = s.profileService.GetOrCreateUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("failed to get or create user: %w", err)
	}

	// Set timestamp if not provided
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	// Set default value if not provided
	if event.Value == 0 {
		event.Value = 1.0
	}

	// Validate event type
	if _, ok := models.EventWeights[event.EventType]; !ok {
		return fmt.Errorf("invalid event type: %s", event.EventType)
	}

	// Insert event into database
	_, err = s.db.Pool.Exec(ctx, `
		INSERT INTO user_events (user_id, game_id, event_type, value, ts)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, event.GameID, event.EventType, event.Value, event.Timestamp)

	if err != nil {
		return fmt.Errorf("failed to insert event: %w", err)
	}

	// Update user profile vector asynchronously
	go func() {
		updateCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.profileService.UpdateUserProfileVector(updateCtx, userID, event.GameID, event.EventType, event.Value); err != nil {
			// Log error but don't fail the request
			fmt.Printf("Failed to update user profile vector: %v\n", err)
		}
	}()

	return nil
}

// GetUserEvents retrieves user events
func (s *EventService) GetUserEvents(ctx context.Context, userID uuid.UUID, limit int) ([]models.UserEvent, error) {
	query := `
		SELECT user_id, game_id, event_type, value, ts
		FROM user_events
		WHERE user_id = $1
		ORDER BY ts DESC
		LIMIT $2
	`

	rows, err := s.db.Pool.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	events := []models.UserEvent{}
	for rows.Next() {
		var event models.UserEvent
		err := rows.Scan(&event.UserID, &event.GameID, &event.EventType, &event.Value, &event.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	return events, nil
}

// GetGameStats retrieves statistics for a game
func (s *EventService) GetGameStats(ctx context.Context, gameID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get play count
	var playCount int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT user_id)
		FROM user_events
		WHERE game_id = $1 AND event_type IN ('open', 'spin', 'session_end')
	`, gameID).Scan(&playCount)

	if err != nil {
		return nil, fmt.Errorf("failed to get play count: %w", err)
	}
	stats["play_count"] = playCount

	// Get like/dislike ratio
	var likes, dislikes int
	err = s.db.Pool.QueryRow(ctx, `
		SELECT 
			COUNT(CASE WHEN event_type = 'like' THEN 1 END) as likes,
			COUNT(CASE WHEN event_type = 'dislike' THEN 1 END) as dislikes
		FROM user_events
		WHERE game_id = $1
	`, gameID).Scan(&likes, &dislikes)

	if err != nil {
		return nil, fmt.Errorf("failed to get like/dislike count: %w", err)
	}
	stats["likes"] = likes
	stats["dislikes"] = dislikes

	// Get average session length
	var avgSessionLength float64
	err = s.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(AVG(value), 0)
		FROM user_events
		WHERE game_id = $1 AND event_type = 'session_end'
	`, gameID).Scan(&avgSessionLength)

	if err != nil {
		return nil, fmt.Errorf("failed to get avg session length: %w", err)
	}
	stats["avg_session_length"] = avgSessionLength

	// Get bounce rate
	var totalOpens, bounces int
	err = s.db.Pool.QueryRow(ctx, `
		SELECT 
			COUNT(CASE WHEN event_type = 'open' THEN 1 END) as opens,
			COUNT(CASE WHEN event_type = 'bounce_5s' THEN 1 END) as bounces
		FROM user_events
		WHERE game_id = $1
	`, gameID).Scan(&totalOpens, &bounces)

	if err != nil {
		return nil, fmt.Errorf("failed to get bounce rate: %w", err)
	}

	bounceRate := 0.0
	if totalOpens > 0 {
		bounceRate = float64(bounces) / float64(totalOpens)
	}
	stats["bounce_rate"] = bounceRate

	return stats, nil
}

// ClearUserHistory clears a user's event history
func (s *EventService) ClearUserHistory(ctx context.Context, userID uuid.UUID) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete user events
	_, err = tx.Exec(ctx, `
		DELETE FROM user_events WHERE user_id = $1
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to delete events: %w", err)
	}

	// Reset user profile vector
	_, err = tx.Exec(ctx, `
		DELETE FROM user_profile_vectors WHERE user_id = $1
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to delete profile vector: %w", err)
	}

	return tx.Commit(ctx)
}
