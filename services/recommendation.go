package services

import (
	"database/sql"
)

type RecommendationService struct {
	DB *sql.DB
}

type Recommendation struct {
	BookID   int     `json:"book_id"`
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	Price    float64 `json:"price"`
	CoverURL string  `json:"cover_url"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
}

type UserPreferences struct {
	UserID             int
	FavoriteCategories []int
	AverageRating      float64
	PriceRange         [2]float64
	ReadingHistory     []int
}

func (rs *RecommendationService) GetRecommendations(userID int, limit int) ([]Recommendation, error) {
	// Get user preferences
	preferences, err := rs.getUserPreferences(userID)
	if err != nil {
		return nil, err
	}

	// Get collaborative filtering recommendations
	collaborativeRecs, err := rs.getCollaborativeRecommendations(userID, limit/2)
	if err != nil {
		collaborativeRecs = []Recommendation{}
	}

	// Get content-based recommendations
	contentRecs, err := rs.getContentBasedRecommendations(preferences, limit/2)
	if err != nil {
		contentRecs = []Recommendation{}
	}

	// Get trending books
	trendingRecs, err := rs.getTrendingBooks(limit / 4)
	if err != nil {
		trendingRecs = []Recommendation{}
	}

	// Combine and deduplicate recommendations
	allRecs := append(collaborativeRecs, contentRecs...)
	allRecs = append(allRecs, trendingRecs...)

	// Remove duplicates and sort by score
	uniqueRecs := rs.deduplicateRecommendations(allRecs)
	rs.sortRecommendations(uniqueRecs)

	if len(uniqueRecs) > limit {
		uniqueRecs = uniqueRecs[:limit]
	}

	return uniqueRecs, nil
}

func (rs *RecommendationService) getUserPreferences(userID int) (*UserPreferences, error) {
	// Get user's order history and preferences
	query := `
		SELECT 
			AVG(r.rating) as avg_rating,
			MIN(b.price) as min_price,
			MAX(b.price) as max_price,
			GROUP_CONCAT(DISTINCT b.category_id) as categories,
			GROUP_CONCAT(DISTINCT oi.book_id) as book_history
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		JOIN books b ON oi.book_id = b.id
		LEFT JOIN reviews r ON b.id = r.book_id AND r.user_id = ?
		WHERE o.user_id = ? AND o.status != 'cancelled'
		GROUP BY o.user_id
	`

	row := rs.DB.QueryRow(query, userID, userID)

	var preferences UserPreferences
	var avgRating sql.NullFloat64
	var minPrice, maxPrice sql.NullFloat64
	var categories, bookHistory sql.NullString

	err := row.Scan(&avgRating, &minPrice, &maxPrice, &categories, &bookHistory)
	if err != nil {
		// Return default preferences if no history
		preferences.UserID = userID
		preferences.AverageRating = 3.0
		preferences.PriceRange = [2]float64{0, 1000000}
		return &preferences, nil
	}

	preferences.UserID = userID
	if avgRating.Valid {
		preferences.AverageRating = avgRating.Float64
	} else {
		preferences.AverageRating = 3.0
	}

	if minPrice.Valid && maxPrice.Valid {
		preferences.PriceRange = [2]float64{minPrice.Float64, maxPrice.Float64}
	} else {
		preferences.PriceRange = [2]float64{0, 1000000}
	}

	// Parse categories and book history
	// This would need proper parsing logic in a real implementation
	preferences.FavoriteCategories = []int{}
	preferences.ReadingHistory = []int{}

	return &preferences, nil
}

func (rs *RecommendationService) getCollaborativeRecommendations(userID int, limit int) ([]Recommendation, error) {
	// Find users with similar preferences
	query := `
		SELECT DISTINCT b.id, b.title, b.author, b.price, b.cover_url,
			COUNT(*) as similarity_score
		FROM books b
		JOIN order_items oi ON b.id = oi.book_id
		JOIN orders o ON oi.order_id = o.id
		WHERE o.user_id IN (
			SELECT DISTINCT o2.user_id
			FROM orders o2
			JOIN order_items oi2 ON o2.id = oi2.order_id
			WHERE oi2.book_id IN (
				SELECT oi3.book_id
				FROM order_items oi3
				JOIN orders o3 ON oi3.order_id = o3.id
				WHERE o3.user_id = ?
			)
			AND o2.user_id != ?
		)
		AND b.id NOT IN (
			SELECT oi4.book_id
			FROM order_items oi4
			JOIN orders o4 ON oi4.order_id = o4.id
			WHERE o4.user_id = ?
		)
		GROUP BY b.id, b.title, b.author, b.price, b.cover_url
		ORDER BY similarity_score DESC
		LIMIT ?
	`

	rows, err := rs.DB.Query(query, userID, userID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recommendations []Recommendation
	for rows.Next() {
		var rec Recommendation
		var score int
		err := rows.Scan(&rec.BookID, &rec.Title, &rec.Author, &rec.Price, &rec.CoverURL, &score)
		if err != nil {
			continue
		}
		rec.Score = float64(score)
		rec.Reason = "Users with similar taste also bought this"
		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

func (rs *RecommendationService) getContentBasedRecommendations(preferences *UserPreferences, limit int) ([]Recommendation, error) {
	// Recommend books based on user's favorite categories and price range
	query := `
		SELECT b.id, b.title, b.author, b.price, b.cover_url,
			AVG(r.rating) as avg_rating,
			COUNT(r.id) as review_count
		FROM books b
		LEFT JOIN reviews r ON b.id = r.book_id
		WHERE b.category_id IN (SELECT DISTINCT category_id FROM books WHERE id IN (?))
		AND b.price BETWEEN ? AND ?
		AND b.stock > 0
		GROUP BY b.id, b.title, b.author, b.price, b.cover_url
		ORDER BY avg_rating DESC, review_count DESC
		LIMIT ?
	`

	// This is a simplified version - in reality, you'd need to handle the IN clause properly
	rows, err := rs.DB.Query(query, preferences.PriceRange[0], preferences.PriceRange[1], limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recommendations []Recommendation
	for rows.Next() {
		var rec Recommendation
		var avgRating sql.NullFloat64
		var reviewCount int
		err := rows.Scan(&rec.BookID, &rec.Title, &rec.Author, &rec.Price, &rec.CoverURL, &avgRating, &reviewCount)
		if err != nil {
			continue
		}

		if avgRating.Valid {
			rec.Score = avgRating.Float64
		} else {
			rec.Score = 3.0
		}
		rec.Reason = "Based on your preferences"
		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

func (rs *RecommendationService) getTrendingBooks(limit int) ([]Recommendation, error) {
	// Get books that are selling well recently
	query := `
		SELECT b.id, b.title, b.author, b.price, b.cover_url,
			SUM(oi.quantity) as sales_count
		FROM books b
		JOIN order_items oi ON b.id = oi.book_id
		JOIN orders o ON oi.order_id = o.id
		WHERE o.created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)
		AND o.status != 'cancelled'
		GROUP BY b.id, b.title, b.author, b.price, b.cover_url
		ORDER BY sales_count DESC
		LIMIT ?
	`

	rows, err := rs.DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recommendations []Recommendation
	for rows.Next() {
		var rec Recommendation
		var salesCount int
		err := rows.Scan(&rec.BookID, &rec.Title, &rec.Author, &rec.Price, &rec.CoverURL, &salesCount)
		if err != nil {
			continue
		}
		rec.Score = float64(salesCount)
		rec.Reason = "Trending now"
		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

func (rs *RecommendationService) deduplicateRecommendations(recs []Recommendation) []Recommendation {
	seen := make(map[int]bool)
	var unique []Recommendation

	for _, rec := range recs {
		if !seen[rec.BookID] {
			seen[rec.BookID] = true
			unique = append(unique, rec)
		}
	}

	return unique
}

func (rs *RecommendationService) sortRecommendations(recs []Recommendation) {
	// Sort by score in descending order
	for i := 0; i < len(recs)-1; i++ {
		for j := i + 1; j < len(recs); j++ {
			if recs[i].Score < recs[j].Score {
				recs[i], recs[j] = recs[j], recs[i]
			}
		}
	}
}
