package quickbooks

import (
	"github.com/google/uuid"
	"testing"
)

func TestSecurityBatchThreeOAuthStateFormat(t *testing.T) {
	value := CreateQuickBooksOAuthState()
	id, err := uuid.Parse(value)
	if err != nil || id.Version() != 4 || len(value) != 36 {
		t.Fatalf("OAuth UUID format changed: %v", err)
	}
}
