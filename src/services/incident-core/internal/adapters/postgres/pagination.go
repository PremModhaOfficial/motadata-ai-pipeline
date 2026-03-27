// Package postgres provides shared pagination helpers for repository adapters.
// [traces-to: US-INC-01.3.01]
package postgres

import (
	"encoding/json"
)

const (
	defaultLimit = 100
	maxLimit     = 1000
)

// paginationParams represents pagination fields parsed from query JSON.
type paginationParams struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// parsePagination extracts limit and offset from query JSON with safe defaults.
// Default limit is 100, max is 1000. Offset defaults to 0.
func parsePagination(queryJSON []byte) (int, int) {
	if len(queryJSON) == 0 {
		return defaultLimit, 0
	}
	var p paginationParams
	if err := json.Unmarshal(queryJSON, &p); err != nil {
		return defaultLimit, 0
	}
	limit := p.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
