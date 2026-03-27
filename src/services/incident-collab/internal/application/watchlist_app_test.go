// Package application tests for watchlist use cases.
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.3.02]
// [traces-to: US-INC-04.3.03]
// [traces-to: US-INC-04.3.04]
// [traces-to: US-INC-04.3.05]
// [traces-to: US-INC-04.3.06]
package application

import (
	"testing"

	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

func TestWatchlistEntry_DefaultNotificationPref(t *testing.T) {
	// [traces-to: US-INC-04.3.01]
	if domain.NotifPrefAll != "all" {
		t.Errorf("expected NotifPrefAll to be 'all', got %q", domain.NotifPrefAll)
	}
}

func TestWatchlistAppService_Constructor(t *testing.T) {
	// [traces-to: US-INC-04.3.01]
	svc := NewWatchlistAppService(nil, nil, nil)
	if svc == nil {
		t.Error("expected non-nil WatchlistAppService")
	}
}

func TestWatchlistNotifyWatchers_NilPublisher(t *testing.T) {
	// [traces-to: US-INC-04.3.06]
	svc := NewWatchlistAppService(nil, nil, nil)
	err := svc.NotifyWatchers(nil, "tenant-1", [16]byte{}, "status_changed")
	if err != nil {
		t.Errorf("expected nil error with nil publisher, got %v", err)
	}
}
