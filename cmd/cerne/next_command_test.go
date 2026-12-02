package main

import (
	"testing"

	"github.com/WilliamSampaio/cerne-cli/internal/workspace"
)

func TestNextCommandFollowsWorkflowState(t *testing.T) {
	for state, want := range map[workspace.ContextWorkflowState]string{
		workspace.ContextWorkflowPending:         "cerne workflow setup",
		workspace.ContextWorkflowNotDeclared:     "cerne context --json",
		workspace.ContextWorkflowReady:           "cerne context --json",
		workspace.ContextWorkflowInvalid:         "cerne context --json",
		workspace.ContextWorkflowUnknownProvider: "cerne context --json",
	} {
		if got := nextCommand(state); got != want {
			t.Errorf("nextCommand(%q) = %q, esperado %q", state, got, want)
		}
	}
}
