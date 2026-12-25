package domain

import (
	"errors"
	"time"
)

// ErrNotFound - общая ошибка для всего проекта: «запись не найдена».
var (
	ErrNotFound           = errors.New("entity not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrUserExists         = errors.New("user already exists")
)

type User struct {
	ID             int64     `json:"id"`
	Email          string    `json:"email"`
	PasswordHash   string    `json:"-"`
	TelegramChatID *int64    `json:"telegram_chat_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type Subscription struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Sport          string    `json:"sport"`
	MinEdgePercent float64   `json:"min_edge_percent"`
	MinOdds        float64   `json:"min_odds"`
	MaxOdds        float64   `json:"max_odds"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type Anomaly struct {
	ID          int64     `json:"id"`
	MatchID     string    `json:"match_id"`
	Sport       string    `json:"sport"`
	Bookmaker   string    `json:"bookmaker"`
	Outcome     string    `json:"outcome"`
	Odds        float64   `json:"odds"`
	FairOdds    float64   `json:"fair_odds"`
	EdgePercent float64   `json:"edge_percent"`
	DetectedAt  time.Time `json:"detected_at"`
}
