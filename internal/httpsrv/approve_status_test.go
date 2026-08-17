package httpsrv_test

import (
	"net/http"
	"testing"

	"microgrid-dispatch/internal/httpsrv"
)

// applyDrillFor applies a drill on cabin-1 for the given crew.
func applyDrillFor(t *testing.T, srv *httpsrv.Server, teamID string) string {
	t.Helper()
	code, body := do(t, srv, "POST", "/api/drills", map[string]any{
		"plan_id": "plan-1", "cabin_id": "cabin-1", "team_id": teamID,
	})
	if code != http.StatusCreated {
		t.Fatalf("apply drill for %s: %d %v", teamID, code, body)
	}
	return body["id"].(string)
}

// TestHTTPApproveDrillStatusMapping covers the status codes the approval endpoint
// reports for each outcome, so operators can tell a scheduling conflict apart
// from a server fault or a missing record.
func TestHTTPApproveDrillStatusMapping(t *testing.T) {
	srv, _ := newServer(t)
	setupCabinAndPlan(t, srv)

	first := applyDrillFor(t, srv, "crew-A")
	second := applyDrillFor(t, srv, "crew-B")

	if code, body := do(t, srv, "POST", "/api/drills/"+first+"/approve", map[string]any{
		"supervisor_id": "sup",
	}); code != http.StatusOK {
		t.Fatalf("first approve: %d %v", code, body)
	}

	t.Run("another crew holding the cabin is a conflict", func(t *testing.T) {
		code, body := do(t, srv, "POST", "/api/drills/"+second+"/approve", nil)
		if code != http.StatusConflict {
			t.Fatalf("code = %d want %d (body %v)", code, http.StatusConflict, body)
		}
	})

	t.Run("re-approving the same drill is a conflict", func(t *testing.T) {
		code, body := do(t, srv, "POST", "/api/drills/"+first+"/approve", nil)
		if code != http.StatusConflict {
			t.Fatalf("code = %d want %d (body %v)", code, http.StatusConflict, body)
		}
	})

	t.Run("an unknown drill is not found", func(t *testing.T) {
		code, body := do(t, srv, "POST", "/api/drills/drill-does-not-exist/approve", nil)
		if code != http.StatusNotFound {
			t.Fatalf("code = %d want %d (body %v)", code, http.StatusNotFound, body)
		}
	})
}

// TestHTTPApproveDrillConflictRepeatsConsistently covers repeated attempts by the
// losing crew: every attempt must report the same conflict, never a server fault.
func TestHTTPApproveDrillConflictRepeatsConsistently(t *testing.T) {
	srv, _ := newServer(t)
	setupCabinAndPlan(t, srv)

	first := applyDrillFor(t, srv, "crew-A")
	second := applyDrillFor(t, srv, "crew-B")
	if code, _ := do(t, srv, "POST", "/api/drills/"+first+"/approve", nil); code != http.StatusOK {
		t.Fatalf("first approve: %d", code)
	}

	for i := 1; i <= 3; i++ {
		code, body := do(t, srv, "POST", "/api/drills/"+second+"/approve", nil)
		if code != http.StatusConflict {
			t.Fatalf("attempt %d: code = %d want %d (body %v)", i, code, http.StatusConflict, body)
		}
	}
}
