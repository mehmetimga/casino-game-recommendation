package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/casino/backend/internal/database"
	"github.com/casino/backend/internal/models"
	"github.com/casino/backend/internal/vector"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ProfileService handles user profile management
type ProfileService struct {
	db     *database.PostgresDB
	redis  *database.RedisClient
	qdrant *vector.QdrantClient
}

// NewProfileService creates a new profile service
func NewProfileService(db *database.PostgresDB, redis *database.RedisClient, qdrant *vector.QdrantClient) *ProfileService {
	return &ProfileService{
		db:     db,
		redis:  redis,
		qdrant: qdrant,
	}
}

// GetOrCreateUser gets an existing user or creates a new one
func (s *ProfileService) GetOrCreateUser(ctx context.Context, userIDStr string) (*models.User, error) {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		// Create new user if ID is invalid
		userID = uuid.New()
	}

	var user models.User
	err = s.db.Pool.QueryRow(ctx, `
		INSERT INTO users (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id
		RETURNING user_id, created_at
	`, userID).Scan(&user.UserID, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get or create user: %w", err)
	}

	// Ensure user preferences exist
	_, err = s.db.Pool.Exec(ctx, `
		INSERT INTO user_prefs (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to create user preferences: %w", err)
	}

	return &user, nil
}

// GetUserPreferences retrieves user preferences
func (s *ProfileService) GetUserPreferences(ctx context.Context, userID uuid.UUID) (*models.UserPreferences, error) {
	var prefs models.UserPreferences
	err := s.db.Pool.QueryRow(ctx, `
		SELECT user_id, languages, providers, mechanics, excluded_themes, 
		       jurisdictions, devices, max_age_rating, discovery_bias, 
		       popularity_weight, updated_at
		FROM user_prefs
		WHERE user_id = $1
	`, userID).Scan(
		&prefs.UserID, &prefs.Languages, &prefs.Providers, &prefs.Mechanics,
		&prefs.ExcludedThemes, &prefs.Jurisdictions, &prefs.Devices,
		&prefs.MaxAgeRating, &prefs.DiscoveryBias, &prefs.PopularityWeight,
		&prefs.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		// Return default preferences
		return &models.UserPreferences{
			UserID:           userID,
			Languages:        []string{"en"},
			Devices:          []string{"desktop", "mobile"},
			MaxAgeRating:     "18+",
			DiscoveryBias:    25,
			PopularityWeight: 25,
		}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	return &prefs, nil
}

// UpdateUserPreferences updates user preferences
func (s *ProfileService) UpdateUserPreferences(ctx context.Context, userID uuid.UUID, prefs map[string]interface{}) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{userID}
	argIdx := 2

	if val, ok := prefs["languages"].([]interface{}); ok {
		languages := make([]string, len(val))
		for i, v := range val {
			languages[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("languages = $%d", argIdx))
		args = append(args, languages)
		argIdx++
	}

	if val, ok := prefs["providers"].([]interface{}); ok {
		providers := make([]string, len(val))
		for i, v := range val {
			providers[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("providers = $%d", argIdx))
		args = append(args, providers)
		argIdx++
	}

	if val, ok := prefs["mechanics"].([]interface{}); ok {
		mechanics := make([]string, len(val))
		for i, v := range val {
			mechanics[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("mechanics = $%d", argIdx))
		args = append(args, mechanics)
		argIdx++
	}

	if val, ok := prefs["excluded_themes"].([]interface{}); ok {
		themes := make([]string, len(val))
		for i, v := range val {
			themes[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("excluded_themes = $%d", argIdx))
		args = append(args, themes)
		argIdx++
	}

	if val, ok := prefs["jurisdictions"].([]interface{}); ok {
		jurisdictions := make([]string, len(val))
		for i, v := range val {
			jurisdictions[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("jurisdictions = $%d", argIdx))
		args = append(args, jurisdictions)
		argIdx++
	}

	if val, ok := prefs["devices"].([]interface{}); ok {
		devices := make([]string, len(val))
		for i, v := range val {
			devices[i] = v.(string)
		}
		updates = append(updates, fmt.Sprintf("devices = $%d", argIdx))
		args = append(args, devices)
		argIdx++
	}

	if val, ok := prefs["max_age_rating"].(string); ok {
		updates = append(updates, fmt.Sprintf("max_age_rating = $%d", argIdx))
		args = append(args, val)
		argIdx++
	}

	if val, ok := prefs["discovery_bias"].(float64); ok {
		updates = append(updates, fmt.Sprintf("discovery_bias = $%d", argIdx))
		args = append(args, int(val))
		argIdx++
	}

	if val, ok := prefs["popularity_weight"].(float64); ok {
		updates = append(updates, fmt.Sprintf("popularity_weight = $%d", argIdx))
		args = append(args, int(val))
		argIdx++
	}

	if len(updates) == 0 {
		return nil // Nothing to update
	}

	query := fmt.Sprintf(`
		UPDATE user_prefs 
		SET %s, updated_at = NOW()
		WHERE user_id = $1
	`, stringJoin(updates, ", "))

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update preferences: %w", err)
	}

	return tx.Commit(ctx)
}

// GetUserProfileVector retrieves the user's profile vector
func (s *ProfileService) GetUserProfileVector(ctx context.Context, userID uuid.UUID) (*models.UserProfileVector, error) {
	// Try to get from Redis cache first
	cacheKey := fmt.Sprintf("profile:vector:%s", userID.String())
	cached, err := s.redis.Client.Get(ctx, cacheKey).Result()
	if err == nil && cached != "" {
		var profile models.UserProfileVector
		if err := json.Unmarshal([]byte(cached), &profile); err == nil {
			return &profile, nil
		}
	}

	// Get from database
	var profile models.UserProfileVector
	err = s.db.Pool.QueryRow(ctx, `
		SELECT user_id, sum_vec, sum_weight, history_game_ids, last_updated
		FROM user_profile_vectors
		WHERE user_id = $1
	`, userID).Scan(
		&profile.UserID, &profile.SumVector, &profile.SumWeight,
		&profile.HistoryGameIDs, &profile.LastUpdated,
	)

	if err == pgx.ErrNoRows {
		// Return empty profile
		return &models.UserProfileVector{
			UserID:         userID,
			SumVector:      make([]float32, 384), // Assuming 384-D vectors
			SumWeight:      0.0,
			HistoryGameIDs: []string{},
			LastUpdated:    time.Now(),
		}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user profile vector: %w", err)
	}

	// Cache in Redis
	if data, err := json.Marshal(profile); err == nil {
		s.redis.Client.Set(ctx, cacheKey, data, 5*time.Minute)
	}

	return &profile, nil
}

// UpdateUserProfileVector updates the user's profile vector with a new event
func (s *ProfileService) UpdateUserProfileVector(ctx context.Context, userID uuid.UUID, gameID string, eventType string, eventValue float64) error {
	// Search for the game by game_id in payload using scroll
	filter := map[string]interface{}{
		"must": []map[string]interface{}{
			{
				"key": "game_id",
				"match": map[string]interface{}{
					"value": gameID,
				},
			},
		},
	}

	searchResp, err := s.qdrant.ScrollPoints(ctx, s.qdrant.CollectionGames, filter, 1)
	if err != nil {
		return fmt.Errorf("failed to search for game: %w", err)
	}

	if len(searchResp.Result) == 0 {
		return fmt.Errorf("game not found: %s", gameID)
	}

	// Get the vector from the result
	var gameVector []float32
	vectorData := searchResp.Result[0].Vector

	switch v := vectorData.(type) {
	case []float32:
		gameVector = v
	case map[string]interface{}:
		// Vector is nested under the vector name
		if vec, ok := v[s.qdrant.VectorName]; ok {
			if vecArray, ok := vec.([]interface{}); ok {
				gameVector = make([]float32, len(vecArray))
				for i, val := range vecArray {
					if f, ok := val.(float64); ok {
						gameVector[i] = float32(f)
					}
				}
			}
		}
	}

	if len(gameVector) == 0 {
		return fmt.Errorf("game vector not found")
	}

	// Get current profile
	profile, err := s.GetUserProfileVector(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user profile: %w", err)
	}

	// Calculate event weight with time decay
	weight := models.EventWeights[eventType] * eventValue

	// Apply time decay to existing sum_weight
	if profile.SumWeight > 0 {
		daysSinceUpdate := time.Since(profile.LastUpdated).Hours() / 24
		decayFactor := math.Exp(-models.DecayLambda * daysSinceUpdate)
		profile.SumWeight *= decayFactor

		// Apply decay to sum_vec
		for i := range profile.SumVector {
			profile.SumVector[i] *= float32(decayFactor)
		}
	}

	// Update sum_vec and sum_weight
	for i := range gameVector {
		if i < len(profile.SumVector) {
			profile.SumVector[i] += gameVector[i] * float32(weight)
		}
	}
	profile.SumWeight += math.Abs(weight)

	// Update history (keep last 500)
	profile.HistoryGameIDs = append([]string{gameID}, profile.HistoryGameIDs...)
	if len(profile.HistoryGameIDs) > 500 {
		profile.HistoryGameIDs = profile.HistoryGameIDs[:500]
	}

	// Normalize vector for storage
	normalizedVector := make([]float32, len(profile.SumVector))
	if profile.SumWeight > 0 {
		for i := range profile.SumVector {
			normalizedVector[i] = profile.SumVector[i] / float32(profile.SumWeight)
		}
	}

	// Update in database
	_, err = s.db.Pool.Exec(ctx, `
		INSERT INTO user_profile_vectors (user_id, sum_vec, sum_weight, history_game_ids, last_updated)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			sum_vec = EXCLUDED.sum_vec,
			sum_weight = EXCLUDED.sum_weight,
			history_game_ids = EXCLUDED.history_game_ids,
			last_updated = EXCLUDED.last_updated
	`, userID, profile.SumVector, profile.SumWeight, profile.HistoryGameIDs)

	if err != nil {
		return fmt.Errorf("failed to update profile vector: %w", err)
	}

	// Update in Qdrant (users collection)
	err = s.qdrant.UpsertVector(ctx, s.qdrant.CollectionUsers, userID.String(), normalizedVector, map[string]interface{}{
		"user_id":      userID.String(),
		"last_updated": time.Now().Unix(),
	})

	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Failed to update Qdrant user vector: %v\n", err)
	}

	// Invalidate Redis cache
	cacheKey := fmt.Sprintf("profile:vector:%s", userID.String())
	s.redis.Client.Del(ctx, cacheKey)

	return nil
}

// Helper function to join strings
func stringJoin(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
