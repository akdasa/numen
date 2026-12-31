package retention

import "testing"

func TestIsEqualDistinguishesProposedPoliciesForTheSameChats(t *testing.T) {
	plan := Plan{
		Current:  readTestPolicy(t, "forever", 0),
		Proposed: readTestPolicy(t, "days", 30),
		Revision: 7,
		Expired:  []string{"chat"},
	}
	other := plan
	if !plan.IsEqual(other) {
		t.Fatal("identical plans differ")
	}
	other.Proposed = readTestPolicy(t, "months", 1)
	if plan.IsEqual(other) {
		t.Error("the proposed policy changed for the same chats")
	}
}
