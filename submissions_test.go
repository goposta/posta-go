package posta

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubmissionQueryEncodesAnswerFilters(t *testing.T) {
	q := &SubmissionQuery{
		ListOptions: ListOptions{Page: 1, Size: 50},
		Tag:         "vip",
		Priority:    "high",
		Answers: map[string]AnswerFilter{
			"nps":        AnswerAtLeast(9),
			"department": AnswerEquals("sales"),
			"day":        AnswerBetween("2026-01-01", "2026-01-31"),
		},
	}
	got := q.values(12).Encode()
	expected := "field.day%5Bgte%5D=2026-01-01&field.day%5Blte%5D=2026-01-31" +
		"&field.department=sales&field.nps%5Bgte%5D=9" +
		"&form_id=12&page=1&priority=high&size=50&tag=vip"
	if got != expected {
		t.Errorf("query\n got %s\nwant %s", got, expected)
	}

	if got := (*SubmissionQuery)(nil).values(3).Encode(); got != "form_id=3" {
		t.Errorf("nil query = %s", got)
	}
}

func TestSubmissionsExportSendsBracketKeys(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/workspaces/current/form-submissions/export" {
			t.Errorf("path = %s", r.URL.Path)
		}
		want := "field.nps%5Blte%5D=6&form_id=4&format=json"
		if r.URL.RawQuery != want {
			t.Errorf("raw query = %s, want %s", r.URL.RawQuery, want)
		}
		if got := r.URL.Query().Get("field.nps[lte]"); got != "6" {
			t.Errorf("decoded field.nps[lte] = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	body, ct, err := New(srv.URL, "psk_test").Submissions.Export(4, "json", &SubmissionQuery{
		Answers: map[string]AnswerFilter{"nps": AnswerAtMost(6)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "[]" || ct != "application/json" {
		t.Errorf("got %q (%s)", body, ct)
	}
}

func TestMessagesSetTeamClearsWithNull(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/workspaces/current/messages/abc/team" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"uuid":"abc","tags":["vip"],"priority":"high"}}`))
	}))
	defer srv.Close()

	msg, err := New(srv.URL, "psk_test").Messages.SetTeam("abc", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := got["team_id"]; !ok || v != nil {
		t.Errorf("body = %v, want team_id: null", got)
	}
	if msg.UUID != "abc" || msg.Priority != "high" || len(msg.Tags) != 1 {
		t.Errorf("message = %+v", msg)
	}
}

func TestMessagesUpdateTagsSendsEmptyLists(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/workspaces/current/messages/abc/tags" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"success":true,"data":{"uuid":"abc"}}`))
	}))
	defer srv.Close()

	if _, err := New(srv.URL, "psk_test").Messages.UpdateTags("abc", []string{"vip"}, nil); err != nil {
		t.Fatal(err)
	}
	if rm, ok := got["remove"].([]any); !ok || len(rm) != 0 {
		t.Errorf("remove = %v, want []", got["remove"])
	}
}
