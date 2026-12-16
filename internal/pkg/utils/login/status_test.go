package login

import (
	"encoding/json"
	"errors"
	"fmt"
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

func TestNoOrgErrorJSON(t *testing.T) {
	m := decode(t, noOrgErrorJSON())
	if m["status"] != "error" || m["code"] != "no_org" {
		t.Errorf("unexpected result: %v", m)
	}
	if msg, _ := m["message"].(string); msg == "" {
		t.Errorf("expected a message: %v", m)
	}
}

func TestErrNoOrg_SurvivesWrapping(t *testing.T) {
	err := fmt.Errorf("authentication failed: %w", fmt.Errorf("%w: %q", errNoOrg, "org-x"))
	if !errors.Is(err, errNoOrg) {
		t.Errorf("expected errors.Is to match errNoOrg")
	}
}
