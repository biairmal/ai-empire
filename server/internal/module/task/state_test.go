package task

import (
	"errors"
	"testing"
)

// allowed is the spec's transition table written out row by row, on purpose
// apart from the code's own table: S3 compares the two.
var allowed = []struct {
	from   Status
	held   Holder // "" = either holder
	event  Event
	to     Status
	toHeld Holder // "" = unchanged
	toMode RunMode
}{
	{StatusBacklog, HeldByAgent, EventStart, StatusQueued, "", ""},
	{StatusBacklog, HeldByOwner, EventMarkReady, StatusQueued, "", RunCheckOnly},
	{StatusQueued, "", EventClaim, StatusRunning, "", ""},
	{StatusQueued, "", EventUnstart, StatusBacklog, "", ""},
	{StatusRunning, "", EventWorkerFinished, StatusChecking, "", ""},
	{StatusRunning, "", EventWorkerBlocked, StatusBlocked, "", ""},
	{StatusChecking, "", EventCheckPassed, StatusReviewing, "", ""},
	{StatusChecking, "", EventCheckFailedRetry, StatusRunning, "", ""},
	{StatusReviewing, "", EventReviewFindingsRetry, StatusRunning, "", ""},
	{StatusReviewing, "", EventReviewDone, StatusPROpen, "", ""},
	{StatusPROpen, "", EventPRNeedsApproval, StatusAwaitingMerge, "", ""},
	{StatusPROpen, "", EventPRMerged, StatusDone, "", ""},
	{StatusPROpen, "", EventPRNeedsRework, StatusQueued, "", ""},
	{StatusPROpen, "", EventPRClosed, StatusBlocked, "", ""},
	{StatusAwaitingMerge, "", EventPRClosed, StatusBlocked, "", ""},
	{StatusAwaitingMerge, "", EventApprove, StatusDone, "", ""},
	{StatusAwaitingMerge, "", EventRequestChanges, StatusQueued, "", ""},
	{StatusRunning, "", EventLeaseLostRetry, StatusQueued, "", ""},
	{StatusChecking, "", EventLeaseLostRetry, StatusQueued, "", ""},
	{StatusReviewing, "", EventLeaseLostRetry, StatusQueued, "", ""},
	{StatusRunning, "", EventLeaseLostFail, StatusFailed, "", ""},
	{StatusChecking, "", EventLeaseLostFail, StatusFailed, "", ""},
	{StatusReviewing, "", EventLeaseLostFail, StatusFailed, "", ""},
	{StatusBlocked, "", EventResume, StatusQueued, "", ""},
	{StatusFailed, "", EventResume, StatusQueued, "", ""},
	{StatusBlocked, "", EventTakeOver, StatusBacklog, HeldByOwner, ""},
	{StatusFailed, "", EventTakeOver, StatusBacklog, HeldByOwner, ""},
	{StatusQueued, "", EventTakeOver, StatusBacklog, HeldByOwner, ""},
	{StatusBacklog, "", EventTakeOver, StatusBacklog, HeldByOwner, ""},
	// Cancel: every status but done, and a cancelled task stays cancelled.
	{StatusBacklog, "", EventCancel, StatusCancelled, "", ""},
	{StatusQueued, "", EventCancel, StatusCancelled, "", ""},
	{StatusRunning, "", EventCancel, StatusCancelled, "", ""},
	{StatusChecking, "", EventCancel, StatusCancelled, "", ""},
	{StatusReviewing, "", EventCancel, StatusCancelled, "", ""},
	{StatusPROpen, "", EventCancel, StatusCancelled, "", ""},
	{StatusAwaitingMerge, "", EventCancel, StatusCancelled, "", ""},
	{StatusBlocked, "", EventCancel, StatusCancelled, "", ""},
	{StatusFailed, "", EventCancel, StatusCancelled, "", ""},
}

// TestTransitionTable (S3): every allowed (status, holder, event) succeeds with
// the right result, and every other combination is refused.
func TestTransitionTable(t *testing.T) {
	for _, from := range Statuses {
		for _, held := range []Holder{HeldByAgent, HeldByOwner} {
			for _, ev := range Events {
				in := State{Status: from, HeldBy: held, RunMode: RunFull}
				got, err := Transition(in, ev)

				var want *struct {
					to     Status
					toHeld Holder
					toMode RunMode
				}
				for _, a := range allowed {
					if a.from == from && a.event == ev && (a.held == "" || a.held == held) {
						if want != nil {
							t.Fatalf("table lists %s/%s/%s twice", from, held, ev)
						}
						want = &struct {
							to     Status
							toHeld Holder
							toMode RunMode
						}{a.to, a.toHeld, a.toMode}
					}
				}
				name := string(from) + "/" + string(held) + "/" + string(ev)
				if want == nil {
					var ill *IllegalTransitionError
					if !errors.As(err, &ill) {
						t.Errorf("%s: err = %v, want refused", name, err)
					}
					if got != in {
						t.Errorf("%s: refused transition changed the state to %+v", name, got)
					}
					continue
				}
				if err != nil {
					t.Errorf("%s: refused: %v", name, err)
					continue
				}
				wantHeld, wantMode := held, RunFull
				if want.toHeld != "" {
					wantHeld = want.toHeld
				}
				if want.toMode != "" {
					wantMode = want.toMode
				}
				if got.Status != want.to || got.HeldBy != wantHeld || got.RunMode != wantMode {
					t.Errorf("%s: got %+v, want %s/%s/%s", name, got, want.to, wantHeld, wantMode)
				}
			}
		}
	}
}
