package api

import (
	"encoding/json"
	"net/http"
	"odds-pulse/internal/domain"
)

type createSubscriptionRequest struct {
	Sport          string  `json:"sport"`
	MinEdgePercent float64 `json:"min_edge_percent"`
	MinOdds        float64 `json:"min_odds"`
	MaxOdds        float64 `json:"max_odds"`
}

func (s *Server) handleCreateSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if req.Sport == "" || req.MinEdgePercent <= 0 || req.MinOdds < 1.0 || req.MaxOdds <= req.MinOdds {
		writeError(w, http.StatusBadRequest, "invalid params")
		return
	}

	sub := &domain.Subscription{
		UserID:         userID,
		Sport:          req.Sport,
		MinEdgePercent: req.MinEdgePercent,
		MinOdds:        req.MinOdds,
		MaxOdds:        req.MaxOdds,
	}

	if err := s.subRepo.Create(r.Context(), sub); err != nil {
		writeInternalError(w, "failed to create subscription", err)
		return
	}

	writeJSON(w, http.StatusCreated, sub)
}

func (s *Server) handleGetSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	subs, err := s.subRepo.GetByUserID(r.Context(), userID)
	if err != nil {
		writeInternalError(w, "failed to get subscriptions", err)
		return
	}

	writeJSON(w, http.StatusOK, subs)
}
