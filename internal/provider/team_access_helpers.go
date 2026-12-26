package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

type teamMemberUser struct {
	ID         int64  `json:"id"`
	Email      string `json:"email"`
	Username   string `json:"username"`
	Role       *int64 `json:"role"`
	CustomRole *struct {
		ID *int64 `json:"id"`
	} `json:"custom_role"`
}

type teamMemberEntry struct {
	User                  teamMemberUser `json:"user"`
	CanEditTags           *bool          `json:"can_edit_tags"`
	CanSeeTimeSpent       *bool          `json:"can_see_time_spent"`
	CanSeeTimeEstimated   *bool          `json:"can_see_time_estimated"`
	CanCreateViews        *bool          `json:"can_create_views"`
	CanSeePointsEstimated *bool          `json:"can_see_points_estimated"`
}

//nolint:errchkjson // map[string]any is safe to marshal
func mustJSON(v map[string]any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// extractMemberFromTeamResponse extracts a member entry from an invite response.
// It matches email case-insensitively when provided, falling back to the last
// member only if no email match is found.
func extractMemberFromTeamResponse(raw []byte, email string) (teamMemberEntry, error) {
	var resp struct {
		Team struct {
			Members []teamMemberEntry `json:"members"`
		} `json:"team"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return teamMemberEntry{}, fmt.Errorf("decoding response: %w", err)
	}
	if len(resp.Team.Members) == 0 {
		return teamMemberEntry{}, errors.New("team.members is empty")
	}
	if email != "" {
		for _, m := range resp.Team.Members {
			if strings.EqualFold(m.User.Email, email) {
				return m, nil
			}
		}
	}
	return resp.Team.Members[len(resp.Team.Members)-1], nil
}

// extractUserIDFromTeamResponse extracts the user ID from a team invite response.
func extractUserIDFromTeamResponse(raw []byte, email string) (string, error) {
	m, err := extractMemberFromTeamResponse(raw, email)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(m.User.ID, 10), nil
}

// extractGuestIDFromTeamResponse extracts the guest ID from a team invite response.
func extractGuestIDFromTeamResponse(raw []byte, email string) (string, error) {
	return extractUserIDFromTeamResponse(raw, email)
}

func resolveUnknownBool(val types.Bool, apiVal *bool) types.Bool {
	if apiVal != nil {
		return types.BoolValue(*apiVal)
	}
	if val.IsUnknown() {
		return types.BoolNull()
	}
	return val
}

func resolveUnknownBoolWithState(plan, state types.Bool) types.Bool {
	if plan.IsUnknown() {
		if !state.IsUnknown() {
			return state
		}
		return types.BoolNull()
	}
	return plan
}

func resolveUnknownInt64WithState(plan, state types.Int64) types.Int64 {
	if plan.IsUnknown() {
		if !state.IsUnknown() {
			return state
		}
		return types.Int64Null()
	}
	return plan
}
