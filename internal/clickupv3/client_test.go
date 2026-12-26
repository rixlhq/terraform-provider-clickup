package clickupv3_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
)

func TestCreateAndGetChatChannel_NullOptionalFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "pk_test" {
			t.Errorf("expected Authorization header pk_test, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		_, _ = w.Write([]byte(`{"data":{"id":"ch-1","name":"general","description":null,"topic":null,"visibility":"PUBLIC","type":"CHANNEL","parent":{"id":"","type":0},"creator":"u1","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","room_updated_at":"2026-01-02T00:00:00Z","workspace_id":"123","archived":false,"links":{"members":"","followers":""}}}`))
	}))
	defer srv.Close()

	client, err := clickupv3.New("pk_test", srv.URL)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := client.CreateChatChannel(context.Background(), &clickupv3.ChatCreateChatChannel{
		Name: "general",
	}, clickupv3.CreateChatChannelParams{WorkspaceID: 123})
	if err != nil {
		t.Fatalf("CreateChatChannel: %v", err)
	}

	created, ok := res.(*clickupv3.ChatPublicApiChatChannelsControllerCreateChatChannel201Response)
	if !ok {
		t.Fatalf("expected 201 response, got %T", res)
	}
	if created.Data.Description.IsSet() || created.Data.Topic.IsSet() {
		t.Fatalf("expected null description/topic to decode as unset OptString")
	}
	if got := created.Data.RoomUpdatedAt.Or(""); got != "2026-01-02T00:00:00Z" {
		t.Fatalf("expected room_updated_at 2026-01-02T00:00:00Z, got %q", got)
	}
}

func TestGetChatChannel_ErrorTraceIDStringAndNull(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantTrace string
		wantNull  bool
	}{
		{
			name:      "string trace_id",
			body:      `{"status":404,"message":"not found","timestamp":1700000000000,"trace_id":"1234567890123456789"}`,
			wantTrace: "1234567890123456789",
			wantNull:  false,
		},
		{
			name:     "null trace_id",
			body:     `{"status":404,"message":"not found","timestamp":1700000000000,"trace_id":null}`,
			wantNull: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			client, err := clickupv3.New("pk_test", srv.URL)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			res, err := client.GetChatChannel(context.Background(), clickupv3.GetChatChannelParams{
				WorkspaceID: 123,
				ChannelID:   "missing",
			})
			if err != nil {
				t.Fatalf("GetChatChannel: %v", err)
			}

			apiErr, ok := res.(*clickupv3.ChatPublicApiErrorResponse)
			if !ok {
				t.Fatalf("expected *clickupv3.ChatPublicApiErrorResponse, got %T", res)
			}
			if apiErr.TraceID.IsNull() != tc.wantNull {
				t.Fatalf("expected TraceID.IsNull()=%v, got %v", tc.wantNull, apiErr.TraceID.IsNull())
			}
			if !tc.wantNull && apiErr.TraceID.Value != tc.wantTrace {
				t.Fatalf("expected trace_id %q, got %q", tc.wantTrace, apiErr.TraceID.Value)
			}
		})
	}
}

func TestDeleteChatChannel_NoContent204(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client, err := clickupv3.New("pk_test", srv.URL)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := client.DeleteChatChannel(context.Background(), clickupv3.DeleteChatChannelParams{
		WorkspaceID: 123,
		ChannelID:   "ch-1",
	})
	if err != nil {
		t.Fatalf("DeleteChatChannel: %v", err)
	}
	if _, ok := res.(*clickupv3.DeleteChatChannelNoContentApplicationJSON); !ok {
		t.Fatalf("expected 204 response, got %T", res)
	}
}

func TestQueryAuditLog_TypedResponseAndPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("cursor"); got != "cur-1" {
			t.Errorf("expected cursor=cur-1, got %q", got)
		}
		if got := r.URL.Query().Get("limit"); got != "25" {
			t.Errorf("expected limit=25, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[{"appName":"auth","auditEventId":"evt-1","endTime":"2026-01-01T00:00:01Z","endTimestamp":1767225601000,"eventStatus":"success","eventType":"USER_LOGIN","startTime":"2026-01-01T00:00:00Z","startTimestamp":1767225600000,"traceId":"tr-1","workspaceId":123}],"next_cursor":"cur-2"}`))
	}))
	defer srv.Close()

	client, err := clickupv3.New("pk_test", srv.URL)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := client.QueryAuditLog(context.Background(), &clickupv3.AutoAuditlogAuditLogQueryRequest{
		Applicability: clickupv3.NewOptAutoAuditlogAuditLogQueryRequestApplicability(
			clickupv3.AutoAuditlogAuditLogQueryRequestApplicabilityChatActivity,
		),
	}, clickupv3.QueryAuditLogParams{
		WorkspaceID: 123,
		Cursor:      clickupv3.NewOptString("cur-1"),
		Limit:       clickupv3.NewOptAutoAuditlogWorkspaceAuditLogPublicControllerQueryAuditLogLimitQuery(25),
	})
	if err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}
	if res.NextCursor != "cur-2" {
		t.Fatalf("expected next_cursor cur-2, got %q", res.NextCursor)
	}
	if len(res.Data) != 1 || res.Data[0].AuditEventId != "evt-1" {
		t.Fatalf("unexpected events: %+v", res.Data)
	}
	if _, err := json.Marshal(res); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
}
