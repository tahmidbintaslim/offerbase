package mcpserver_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/offerbase/offerbase/internal/applications"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/mcpserver"
	"github.com/offerbase/offerbase/internal/profile"
)

func TestMCPToolsAreScopedAndReadOnly(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	users := &auth.Service{Pool: pool, AllowSignup: true}
	a, _ := users.Signup(ctx, "a@example.com", "test-password-123")
	b, _ := users.Signup(ctx, "b@example.com", "test-password-123")
	js := &jobs.Service{Pool: pool}
	svcs := mcpserver.Services{Profile: &profile.Service{Pool: pool}, Evidence: &evidence.Service{Pool: pool},
		Jobs: js, Applications: &applications.Service{Pool: pool, Jobs: js}}

	aJob, _, err := js.Capture(ctx, a.ID, jobs.Job{Company: "Acme", Title: "Eng", Description: strings.Repeat("Build reliable APIs with the team. ", 60),
		Notes: map[string]any{"type": "doc"}})
	if err != nil {
		t.Fatal(err)
	}
	bJob, _, _ := js.Capture(ctx, b.ID, jobs.Job{Company: "Beta", Title: "Eng"})
	svcs.Evidence.Create(ctx, a.ID, evidence.Item{Kind: "project", Title: "Go microservices migration"})
	svcs.Evidence.Create(ctx, b.ID, evidence.Item{Kind: "project", Title: "Other microservices work"})

	st, ct := mcp.NewInMemoryTransports()
	if _, err := mcpserver.New(svcs, a.ID).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s is not marked read-only", tool.Name)
		}
	}
	slices.Sort(names)
	if want := []string{"get_job", "get_profile", "list_applications", "list_jobs", "search_evidence"}; !slices.Equal(names, want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}

	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return res
	}
	structured := func(res *mcp.CallToolResult, v any) {
		t.Helper()
		raw, _ := json.Marshal(res.StructuredContent)
		json.Unmarshal(raw, v)
	}

	var listed struct{ Jobs []jobs.Job }
	listRes := call("list_jobs", map[string]any{})
	structured(listRes, &listed)
	if len(listed.Jobs) != 1 || listed.Jobs[0].ID != aJob.ID || len(listed.Jobs[0].Description) > 503 {
		t.Fatalf("list_jobs: %+v", listed)
	}
	if raw, _ := json.Marshal(listRes); strings.Contains(string(raw), "notes") {
		t.Fatalf("list_jobs must not include notes: %s", raw)
	}
	var full jobs.Job
	structured(call("get_job", map[string]any{"id": aJob.ID}), &full)
	if len(full.Description) != 2100 || full.Notes["type"] != "doc" {
		t.Fatalf("get_job description length %d, notes %v", len(full.Description), full.Notes)
	}
	if res := call("get_job", map[string]any{"id": bJob.ID}); !res.IsError {
		t.Fatal("get_job returned another user's job")
	}
	var found struct{ Items []evidence.Item }
	structured(call("search_evidence", map[string]any{"query": "microservices"}), &found)
	if len(found.Items) != 1 || found.Items[0].Title != "Go microservices migration" {
		t.Fatalf("search_evidence: %+v", found)
	}
	if res := call("list_applications", map[string]any{}); res.IsError {
		t.Fatalf("list_applications errored: %+v", res.Content)
	}
	if res := call("get_profile", map[string]any{}); res.IsError {
		t.Fatalf("get_profile errored: %+v", res.Content)
	}
}
