package app_test

import (
	"errors"
	"testing"

	"microgrid-dispatch/internal/app"
	"microgrid-dispatch/internal/domain/blackstart"
	"microgrid-dispatch/internal/domain/cabin"
)

// twoDrills seeds a cabin plus plan and applies one drill per crew on the same
// cabin, so the second approval has to contend for the cabin work lock.
func twoDrills(t *testing.T, s *app.Service) (string, string) {
	t.Helper()
	cabinID, planID := seed(t, s)
	first, err := s.ApplyDrill(planID, cabinID, "crew-A")
	if err != nil {
		t.Fatalf("apply first drill: %v", err)
	}
	second, err := s.ApplyDrill(planID, cabinID, "crew-B")
	if err != nil {
		t.Fatalf("apply second drill: %v", err)
	}
	return first.ID, second.ID
}

// TestApproveDrillLockConflictIsIdentifiable covers the work-lock contention
// result: when another crew already holds the cabin, the rejection must be
// identifiable as a lock conflict so callers can report it as a conflict rather
// than as an internal failure.
func TestApproveDrillLockConflictIsIdentifiable(t *testing.T) {
	s := newService()
	firstID, secondID := twoDrills(t, s)

	if _, err := s.ApproveDrill(firstID, "sup"); err != nil {
		t.Fatalf("first approve: %v", err)
	}

	_, err := s.ApproveDrill(secondID, "sup")
	if err == nil {
		t.Fatal("expected the second approval to be rejected while another crew holds the cabin")
	}
	if !errors.Is(err, cabin.ErrLockHeld) {
		t.Fatalf("errors.Is(err, cabin.ErrLockHeld) = false for %#v; a lock conflict must stay identifiable", err)
	}
	if errors.Is(err, cabin.ErrCabinNotFound) || errors.Is(err, blackstart.ErrDrillNotFound) ||
		errors.Is(err, blackstart.ErrInvalidTransition) {
		t.Fatalf("lock conflict matched an unrelated condition: %v", err)
	}
}

// TestApproveDrillLockConflictLeavesLoserRequestable covers the rollback: the
// crew that lost the contention keeps a requestable drill and the cabin stays
// with its original holder.
func TestApproveDrillLockConflictLeavesLoserRequestable(t *testing.T) {
	s := newService()
	firstID, secondID := twoDrills(t, s)

	if _, err := s.ApproveDrill(firstID, "sup"); err != nil {
		t.Fatalf("first approve: %v", err)
	}
	if _, err := s.ApproveDrill(secondID, "sup"); err == nil {
		t.Fatal("expected the second approval to be rejected")
	}

	loser, err := s.GetDrill(secondID)
	if err != nil {
		t.Fatalf("get loser drill: %v", err)
	}
	if loser.Status != blackstart.StatusRequested {
		t.Fatalf("loser drill status = %s, want %s", loser.Status, blackstart.StatusRequested)
	}
	c, err := s.GetCabin(loser.CabinID)
	if err != nil {
		t.Fatalf("get cabin: %v", err)
	}
	if c.LockHolder != "crew-A" {
		t.Fatalf("cabin lock holder = %q, want crew-A", c.LockHolder)
	}
}

// TestApproveDrillOtherFailuresStayIdentifiable pins the remaining approval
// failure modes so each keeps its own identifiable condition.
func TestApproveDrillOtherFailuresStayIdentifiable(t *testing.T) {
	s := newService()
	firstID, _ := twoDrills(t, s)

	if _, err := s.ApproveDrill("drill-does-not-exist", "sup"); !errors.Is(err, blackstart.ErrDrillNotFound) {
		t.Fatalf("approve unknown drill: err = %v, want ErrDrillNotFound", err)
	}
	if _, err := s.ApproveDrill(firstID, "sup"); err != nil {
		t.Fatalf("first approve: %v", err)
	}
	if _, err := s.ApproveDrill(firstID, "sup"); !errors.Is(err, blackstart.ErrInvalidTransition) {
		t.Fatalf("re-approve the same drill: err = %v, want ErrInvalidTransition", err)
	}
}

// TestApproveDrillSucceedsAfterTheCabinIsReleased pins the positive path: once
// the holding crew's drill is cancelled another crew can be approved.
func TestApproveDrillSucceedsAfterTheCabinIsReleased(t *testing.T) {
	s := newService()
	cabinID, planID := seed(t, s)

	first, _ := s.ApplyDrill(planID, cabinID, "crew-A")
	if _, err := s.ApproveDrill(first.ID, "sup"); err != nil {
		t.Fatalf("first approve: %v", err)
	}
	if _, err := s.CancelDrill(first.ID); err != nil {
		t.Fatalf("cancel first drill: %v", err)
	}

	second, _ := s.ApplyDrill(planID, cabinID, "crew-B")
	if _, err := s.ApproveDrill(second.ID, "sup"); err != nil {
		t.Fatalf("approve after the cabin was released: %v", err)
	}
}
