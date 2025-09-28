package stats

import (
	"testing"
	"time"

	"github.com/luuan11/stress-test/pkg/types"
)

func TestNew(t *testing.T) {
	stats := New()

	if stats == nil {
		t.Fatal("New() returned nil")
	}

	if stats.StatusCodes == nil {
		t.Fatal("StatusCodes map not initialized")
	}

	if stats.StartTime.IsZero() {
		t.Fatal("StartTime not set")
	}
}

func TestAddResult(t *testing.T) {
	stats := New()

	result := types.RequestResult{
		StatusCode: 200,
		Duration:   time.Millisecond * 100,
	}

	stats.AddResult(result)

	if stats.TotalRequests != 1 {
		t.Errorf("Expected TotalRequests to be 1, got %d", stats.TotalRequests)
	}

	if stats.StatusCodes[200] != 1 {
		t.Errorf("Expected status code 200 count to be 1, got %d", stats.StatusCodes[200])
	}
}

func TestAddResultWithError(t *testing.T) {
	stats := New()

	result := types.RequestResult{
		Duration: time.Millisecond * 100,
		Error:    &mockError{"connection refused"},
	}

	stats.AddResult(result)

	if stats.TotalRequests != 1 {
		t.Errorf("Expected TotalRequests to be 1, got %d", stats.TotalRequests)
	}

	if stats.Errors != 1 {
		t.Errorf("Expected Errors to be 1, got %d", stats.Errors)
	}
}

type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}
