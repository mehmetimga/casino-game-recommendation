package services

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/casino/backend/internal/models"
	"github.com/casino/backend/internal/vector"
	"github.com/google/uuid"
)

// RecommendationService handles game recommendations
type RecommendationService struct {
	qdrant         *vector.QdrantClient
	profileService *ProfileService
}

// NewRecommendationService creates a new recommendation service
func NewRecommendationService(qdrant *vector.QdrantClient, profileService *ProfileService) *RecommendationService {
	return &RecommendationService{
		qdrant:         qdrant,
		profileService: profileService,
	}
}

// GetHomeRecommendations generates home page recommendations
func (s *RecommendationService) GetHomeRecommendations(ctx context.Context, userID uuid.UUID, limit int, isExcluded bool) (*models.HomeRecommendations, error) {
	if limit <= 0 {
		limit = 24
	}

	// Get user preferences
	prefs, err := s.profileService.GetUserPreferences(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	// If user is self-excluded, return generic recommendations only
	if isExcluded {
		return s.getGenericRecommendations(ctx, prefs, limit)
	}

	// Get user profile vector
	profile, err := s.profileService.GetUserProfileVector(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	rows := []models.RecommendationRow{}

	// Row 1: "Because you played" - Content-based recommendations
	if profile.SumWeight > 0 {
		contentRecs, err := s.getContentBasedRecommendations(ctx, profile, prefs, limit/3)
		if err == nil && len(contentRecs) > 0 {
			rows = append(rows, models.RecommendationRow{
				Title:  "Because you played",
				Reason: "similar_to_profile",
				Items:  contentRecs,
			})
		}
	}

	// Row 2: "Players like you also played" - Collaborative filtering
	collabRecs, err := s.getCollaborativeRecommendations(ctx, userID, profile, prefs, limit/3)
	if err == nil && len(collabRecs) > 0 {
		rows = append(rows, models.RecommendationRow{
			Title:  "Players like you also played",
			Reason: "same_type_users",
			Items:  collabRecs,
		})
	}

	// Row 3: "New & Hot" - Fresh and popular games
	newHotRecs, err := s.getNewAndHotRecommendations(ctx, prefs, profile.HistoryGameIDs, limit/3)
	if err == nil && len(newHotRecs) > 0 {
		rows = append(rows, models.RecommendationRow{
			Title:  "New & Hot",
			Reason: "fresh_plus_pop",
			Items:  newHotRecs,
		})
	}

	// If we don't have enough rows, add a general recommendations row
	if len(rows) < 2 {
		generalRecs, err := s.getGeneralRecommendations(ctx, prefs, profile.HistoryGameIDs, limit/3)
		if err == nil && len(generalRecs) > 0 {
			rows = append(rows, models.RecommendationRow{
				Title:  "Recommended for you",
				Reason: "general",
				Items:  generalRecs,
			})
		}
	}

	return &models.HomeRecommendations{Rows: rows}, nil
}

// getContentBasedRecommendations gets recommendations based on user profile
func (s *RecommendationService) getContentBasedRecommendations(ctx context.Context, profile *models.UserProfileVector, prefs *models.UserPreferences, limit int) ([]models.Game, error) {
	// Normalize profile vector
	normalizedVector := make([]float32, len(profile.SumVector))
	if profile.SumWeight > 0 {
		for i := range profile.SumVector {
			normalizedVector[i] = profile.SumVector[i] / float32(profile.SumWeight)
		}
	}

	// Build filter
	filter := s.qdrant.BuildFilter(prefs, nil)

	// Create recommendation request
	req := vector.RecommendRequest{
		Positive:    []interface{}{normalizedVector},
		Negative:    []interface{}{}, // TODO: Add recently disliked/bounced games
		Filter:      filter,
		Limit:       limit * 2, // Get extra for filtering
		WithPayload: true,
		Using:       s.qdrant.VectorName,
		Params: map[string]interface{}{
			"ef": 128,
		},
	}

	// Execute recommendation query
	resp, err := s.qdrant.Recommend(ctx, s.qdrant.CollectionGames, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get recommendations: %w", err)
	}

	// Convert to games and apply re-ranking
	games := s.convertAndRankGames(resp.Result, prefs, profile.HistoryGameIDs)

	if len(games) > limit {
		games = games[:limit]
	}

	return games, nil
}

// getCollaborativeRecommendations gets recommendations based on similar users
func (s *RecommendationService) getCollaborativeRecommendations(ctx context.Context, userID uuid.UUID, profile *models.UserProfileVector, prefs *models.UserPreferences, limit int) ([]models.Game, error) {
	// Find similar users
	normalizedVector := make([]float32, len(profile.SumVector))
	if profile.SumWeight > 0 {
		for i := range profile.SumVector {
			normalizedVector[i] = profile.SumVector[i] / float32(profile.SumWeight)
		}
	}

	// Search for similar users
	userSearchReq := vector.SearchRequest{
		Vector:      normalizedVector,
		Limit:       10, // Find top 10 similar users
		WithPayload: true,
		Filter: map[string]interface{}{
			"must_not": []map[string]interface{}{
				{
					"key": "user_id",
					"match": map[string]interface{}{
						"value": userID.String(),
					},
				},
			},
		},
	}

	userResp, err := s.qdrant.Search(ctx, s.qdrant.CollectionUsers, userSearchReq)
	if err != nil || len(userResp.Result) == 0 {
		// Fallback to general recommendations
		return s.getGeneralRecommendations(ctx, prefs, profile.HistoryGameIDs, limit)
	}

	// TODO: Aggregate game IDs from similar users' history
	// For now, we'll use a simplified approach

	// For MVP, return popular games filtered by preferences
	return s.getGeneralRecommendations(ctx, prefs, profile.HistoryGameIDs, limit)
}

// getNewAndHotRecommendations gets new and popular games
func (s *RecommendationService) getNewAndHotRecommendations(ctx context.Context, prefs *models.UserPreferences, excludeGameIDs []string, limit int) ([]models.Game, error) {
	filter := s.qdrant.BuildFilter(prefs, nil)

	// Add recency filter (games released in last 90 days)
	// This is simplified - in production you'd have proper date filtering

	// Search for popular games
	req := vector.SearchRequest{
		Filter:      filter,
		Limit:       limit * 2,
		WithPayload: true,
	}

	// For MVP, we'll do a regular search and sort by popularity
	resp, err := s.qdrant.Search(ctx, s.qdrant.CollectionGames, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get new and hot games: %w", err)
	}

	games := s.convertSearchResults(resp.Result, excludeGameIDs)

	// Sort by popularity and recency
	sort.Slice(games, func(i, j int) bool {
		return games[i].Popularity > games[j].Popularity
	})

	if len(games) > limit {
		games = games[:limit]
	}

	return games, nil
}

// getGeneralRecommendations gets general recommendations
func (s *RecommendationService) getGeneralRecommendations(ctx context.Context, prefs *models.UserPreferences, excludeGameIDs []string, limit int) ([]models.Game, error) {
	filter := s.qdrant.BuildFilter(prefs, nil)

	req := vector.SearchRequest{
		Filter:      filter,
		Limit:       limit * 2,
		WithPayload: true,
	}

	resp, err := s.qdrant.Search(ctx, s.qdrant.CollectionGames, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get general recommendations: %w", err)
	}

	games := s.convertSearchResults(resp.Result, excludeGameIDs)

	if len(games) > limit {
		games = games[:limit]
	}

	return games, nil
}

// getGenericRecommendations returns non-personalized recommendations for excluded users
func (s *RecommendationService) getGenericRecommendations(ctx context.Context, prefs *models.UserPreferences, limit int) (*models.HomeRecommendations, error) {
	filter := s.qdrant.BuildFilter(prefs, nil)

	req := vector.SearchRequest{
		Filter:      filter,
		Limit:       limit,
		WithPayload: true,
	}

	resp, err := s.qdrant.Search(ctx, s.qdrant.CollectionGames, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get generic recommendations: %w", err)
	}

	games := s.convertSearchResults(resp.Result, nil)

	return &models.HomeRecommendations{
		Rows: []models.RecommendationRow{
			{
				Title:  "Popular Games",
				Reason: "popular",
				Items:  games,
			},
		},
	}, nil
}

// GetSimilarGames gets games similar to a specific game
func (s *RecommendationService) GetSimilarGames(ctx context.Context, userID uuid.UUID, gameID string, limit int) ([]models.Game, error) {
	if limit <= 0 {
		limit = 12
	}

	// Get user preferences for filtering
	prefs, err := s.profileService.GetUserPreferences(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	// First, find the game by game_id to get its point ID
	searchFilter := map[string]interface{}{
		"must": []map[string]interface{}{
			{
				"key": "game_id",
				"match": map[string]interface{}{
					"value": gameID,
				},
			},
		},
	}
	searchResp, err := s.qdrant.ScrollPoints(ctx, s.qdrant.CollectionGames, searchFilter, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to find game: %w", err)
	}
	if len(searchResp.Result) == 0 {
		return nil, fmt.Errorf("game not found: %s", gameID)
	}

	// Get the numeric point ID
	pointID := searchResp.Result[0].ID

	// Build filter
	filter := s.qdrant.BuildFilter(prefs, nil)

	// Create recommendation request using the game's point ID as positive example
	req := vector.RecommendRequest{
		Positive:    []interface{}{pointID}, // Use numeric point ID
		Filter:      filter,
		Limit:       limit + 1, // +1 to exclude the game itself
		WithPayload: true,
		Using:       s.qdrant.VectorName,
	}

	// Execute recommendation query
	resp, err := s.qdrant.Recommend(ctx, s.qdrant.CollectionGames, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get similar games: %w", err)
	}

	// Convert results, excluding the source game
	games := []models.Game{}
	for _, result := range resp.Result {
		if result.ID == gameID {
			continue
		}
		game := s.convertToGame(result)
		games = append(games, game)
	}

	if len(games) > limit {
		games = games[:limit]
	}

	return games, nil
}

// convertAndRankGames converts search results to games and applies re-ranking
func (s *RecommendationService) convertAndRankGames(results []vector.SearchResult, prefs *models.UserPreferences, excludeGameIDs []string) []models.Game {
	// Create exclusion set for O(1) lookup
	excludeSet := make(map[string]bool)
	for _, id := range excludeGameIDs {
		excludeSet[id] = true
	}

	games := []models.Game{}
	for _, result := range results {
		// Check if game_id is in excludeSet
		if gid, ok := result.Payload["game_id"].(string); ok && excludeSet[gid] {
			continue
		}

		game := s.convertToGame(result)

		// Calculate blended score
		wSim := 1.0 - float64(prefs.DiscoveryBias)/100.0 - float64(prefs.PopularityWeight)/100.0
		wPop := float64(prefs.PopularityWeight) / 100.0
		wNew := float64(prefs.DiscoveryBias) / 100.0

		// Fresh bonus (simplified - in production would check actual release date)
		freshBonus := 0.0
		if game.Popularity < 0.5 { // Assume less popular games are newer
			freshBonus = 0.2
		}

		game.Score = wSim*result.Score + wPop*game.Popularity + wNew*freshBonus
		games = append(games, game)
	}

	// Sort by blended score
	sort.Slice(games, func(i, j int) bool {
		return games[i].Score > games[j].Score
	})

	return games
}

// convertSearchResults converts search results to games
func (s *RecommendationService) convertSearchResults(results []vector.SearchResult, excludeGameIDs []string) []models.Game {
	excludeSet := make(map[string]bool)
	for _, id := range excludeGameIDs {
		excludeSet[id] = true
	}

	games := []models.Game{}
	for _, result := range results {
		// Check if game_id is in excludeSet
		if gid, ok := result.Payload["game_id"].(string); ok && excludeSet[gid] {
			continue
		}
		games = append(games, s.convertToGame(result))
	}

	return games
}

// getIDAsString converts the ID interface to string
func getIDAsString(id interface{}) string {
	switch v := id.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%d", int64(v))
	case int:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// convertToGame converts a search result to a game model
func (s *RecommendationService) convertToGame(result vector.SearchResult) models.Game {
	// Get game_id from payload instead of using the numeric ID
	gameID := ""
	if gid, ok := result.Payload["game_id"].(string); ok {
		gameID = gid
	}

	game := models.Game{
		GameID: gameID,
		Score:  result.Score,
	}

	// Extract fields from payload
	if title, ok := result.Payload["title"].(string); ok {
		game.Title = title
	}
	if provider, ok := result.Payload["provider"].(string); ok {
		game.Provider = provider
	}
	if mechanics, ok := result.Payload["mechanics"].([]interface{}); ok {
		game.Mechanics = make([]string, len(mechanics))
		for i, m := range mechanics {
			if str, ok := m.(string); ok {
				game.Mechanics[i] = str
			}
		}
	}
	if features, ok := result.Payload["feature_tags"].([]interface{}); ok {
		game.FeatureTags = make([]string, len(features))
		for i, f := range features {
			if str, ok := f.(string); ok {
				game.FeatureTags[i] = str
			}
		}
	}
	if themes, ok := result.Payload["theme_tags"].([]interface{}); ok {
		game.ThemeTags = make([]string, len(themes))
		for i, t := range themes {
			if str, ok := t.(string); ok {
				game.ThemeTags[i] = str
			}
		}
	}
	if volatility, ok := result.Payload["volatility"].(string); ok {
		game.Volatility = volatility
	}
	if rtp, ok := result.Payload["rtp"].(float64); ok {
		game.RTP = rtp
	}
	if popularity, ok := result.Payload["popularity"].(float64); ok {
		game.Popularity = popularity
	}
	if imageURL, ok := result.Payload["image_url"].(string); ok {
		game.ImageURL = imageURL
	}
	if devices, ok := result.Payload["devices"].([]interface{}); ok {
		game.Devices = make([]string, len(devices))
		for i, d := range devices {
			if str, ok := d.(string); ok {
				game.Devices[i] = str
			}
		}
	}
	if languages, ok := result.Payload["languages"].([]interface{}); ok {
		game.Languages = make([]string, len(languages))
		for i, l := range languages {
			if str, ok := l.(string); ok {
				game.Languages[i] = str
			}
		}
	}
	if jurisdictions, ok := result.Payload["jurisdictions"].([]interface{}); ok {
		game.Jurisdictions = make([]string, len(jurisdictions))
		for i, j := range jurisdictions {
			if str, ok := j.(string); ok {
				game.Jurisdictions[i] = str
			}
		}
	}
	if ageRating, ok := result.Payload["age_rating"].(string); ok {
		game.AgeRating = ageRating
	}
	if releaseDate, ok := result.Payload["release_date"].(string); ok {
		game.ReleaseDate = releaseDate
	}

	return game
}

// ApplyDiversification applies max-marginal-relevance diversification
func (s *RecommendationService) ApplyDiversification(games []models.Game, lambda float64) []models.Game {
	if len(games) <= 1 {
		return games
	}

	diversified := []models.Game{games[0]}
	remaining := games[1:]

	for len(diversified) < len(games) && len(remaining) > 0 {
		bestIdx := -1
		bestScore := -math.MaxFloat64

		for i, candidate := range remaining {
			// Calculate relevance score (already in game.Score)
			relevance := candidate.Score

			// Calculate diversity score (minimum similarity to selected items)
			minSimilarity := 1.0
			for _, selected := range diversified {
				similarity := s.calculateGameSimilarity(candidate, selected)
				if similarity < minSimilarity {
					minSimilarity = similarity
				}
			}

			// MMR score
			mmrScore := lambda*relevance - (1-lambda)*minSimilarity

			if mmrScore > bestScore {
				bestScore = mmrScore
				bestIdx = i
			}
		}

		if bestIdx >= 0 {
			diversified = append(diversified, remaining[bestIdx])
			remaining = append(remaining[:bestIdx], remaining[bestIdx+1:]...)
		} else {
			break
		}
	}

	return diversified
}

// calculateGameSimilarity calculates similarity between two games based on features
func (s *RecommendationService) calculateGameSimilarity(a, b models.Game) float64 {
	// Simple Jaccard similarity based on mechanics and themes
	set1 := make(map[string]bool)
	set2 := make(map[string]bool)

	for _, m := range a.Mechanics {
		set1[m] = true
	}
	for _, t := range a.ThemeTags {
		set1[t] = true
	}

	for _, m := range b.Mechanics {
		set2[m] = true
	}
	for _, t := range b.ThemeTags {
		set2[t] = true
	}

	// Calculate intersection and union
	intersection := 0
	for k := range set1 {
		if set2[k] {
			intersection++
		}
	}

	union := len(set1) + len(set2) - intersection

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}
