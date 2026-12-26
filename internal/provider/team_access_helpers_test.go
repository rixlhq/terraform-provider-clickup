//nolint:testpackage // tests for unexported helpers
package provider

import (
	"testing"
)

func TestExtractTeamIDsEmailMatchingAndFallback(t *testing.T) {
	raw := []byte(`{
		"team": {
			"members": [
				{"user": {"id": 11, "email": "First@Example.com"}},
				{"user": {"id": 22, "email": "second@example.com"}}
			]
		}
	}`)

	userID, err := extractUserIDFromTeamResponse(raw, "first@example.com")
	if err != nil || userID != "11" {
		t.Fatalf("expected matched user id 11, got %q (err=%v)", userID, err)
	}

	guestID, err := extractGuestIDFromTeamResponse(raw, "missing@example.com")
	if err != nil || guestID != "22" {
		t.Fatalf("expected fallback guest id 22, got %q (err=%v)", guestID, err)
	}
}
