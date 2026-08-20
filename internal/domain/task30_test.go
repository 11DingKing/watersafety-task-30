package domain

import "testing"

func TestReturnedCaseRequiresReroutingOnResubmit(t *testing.T) {
	if !ResubmitRoutingRequired(StatusReturned) {
		t.Fatal("returned case was resubmitted without re-routing")
	}
	if ResubmitRoutingRequired(StatusCompleted) {
		t.Fatal("completed case was marked for resubmission")
	}
}
