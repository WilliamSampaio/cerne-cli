package main

import "github.com/WilliamSampaio/cerne-cli/internal/workspace"

// nextCommand returns the command `cerne status` suggests next, from the same workflow state
// that `cerne context --json` publishes (spec 021, FR-002).
func nextCommand(state workspace.ContextWorkflowState) string {
	if state == workspace.ContextWorkflowPending {
		return "cerne workflow setup"
	}
	return "cerne context --json"
}
