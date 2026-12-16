package login

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/pinecone-io/cli/internal/pkg/utils/configuration/state"
)

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("invalid JSON %q: %v", s, err)
	}
	return m
}

func TestAuthResultJSON_Authenticated(t *testing.T) {
	m := decode(t, authResultJSON("a@b.com", state.TargetOrganization{Id: "o1", Name: "Org"}, state.TargetProject{Id: "p1", Name: "Default"}))
	if m["status"] != "authenticated" || m["project_id"] != "p1" || m["project_name"] != "Default" {
		t.Errorf("unexpected result: %v", m)
	}
	if _, ok := m["next_command"]; ok {
		t.Errorf("authenticated result must not include next_command: %v", m)
	}
}

func TestAuthResultJSON_NeedsProject(t *testing.T) {
	m := decode(t, authResultJSON("a@b.com", state.TargetOrganization{Id: "o1", Name: "Org"}, state.TargetProject{}))
	if m["status"] != "needs_project" || m["org_id"] != "o1" || m["org_name"] != "Org" || m["email"] != "a@b.com" {
		t.Errorf("unexpected result: %v", m)
	}
	if m["next_command"] != "pc project create --name default --target --json" {
		t.Errorf("unexpected next_command: %v", m["next_command"])
	}
	if _, ok := m["project_id"]; ok {
		t.Errorf("needs_project result must not include project_id: %v", m)
	}
}

func TestErrorJSON(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
		wantOrg  string
	}{
		{"no org", &noOrgError{OrgId: "org-x"}, "no_org", "org-x"},
		{"no org wrapped", fmt.Errorf("wrap: %w", &noOrgError{OrgId: "org-x"}), "no_org", "org-x"},
		{"auth failed", fmt.Errorf("%w: access_denied", errAuthFailed), "auth_failed", ""},
		{"timeout", errTimeout, "timeout", ""},
		{"other", errors.New("an auth session for a different organization is in progress"), "login_failed", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := decode(t, errorJSON(tt.err))
			if m["status"] != "error" || m["code"] != tt.wantCode || m["message"] != tt.err.Error() {
				t.Errorf("unexpected result: %v", m)
			}
			if got, _ := m["org_id"].(string); got != tt.wantOrg {
				t.Errorf("org_id = %q, want %q", got, tt.wantOrg)
			}
		})
	}
}

func TestNoOrgErrorMessage_StatesFix(t *testing.T) {
	msg := (&noOrgError{OrgId: "org-x"}).Error()
	for _, want := range []string{"org-x", "pc organization list", `pc target --org "ORG_NAME"`} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q missing %q", msg, want)
		}
	}
}
