package localbackup

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCustomerServiceReadCursorCannotRewindDuringModuleRecovery(t *testing.T) {
	createTicketGraph := func(customerReadMessageID string, hasReadCursorColumn bool) *moduleRecoveryRowDependencyGraph {
		columns := map[string]bool{"id": true, "category": true, "status_version": true}
		values := map[string]json.RawMessage{
			"id":             json.RawMessage(`1`),
			"category":       json.RawMessage(`"customer_service"`),
			"status_version": json.RawMessage(`1`),
		}
		if hasReadCursorColumn {
			columns["customer_last_read_message_id"] = true
			values["customer_last_read_message_id"] = json.RawMessage(customerReadMessageID)
		}
		row := &moduleRecoveryDependencyRow{Values: values, Identity: `{"id":1}`}
		return &moduleRecoveryRowDependencyGraph{
			Observation: &moduleRecoveryDatabaseObservation{
				Columns:     map[string]map[string]bool{"tickets": columns},
				PrimaryKeys: map[string][]string{"tickets": {"id"}},
			},
			Rows:   map[string]map[string]*moduleRecoveryDependencyRow{"tickets": {row.Identity: row}},
			Scoped: map[string]map[string]bool{"tickets": {row.Identity: true}},
			Report: &ModuleRecoveryRowInspection{IssueCounts: map[string]int{}, BlockingIssueCounts: map[string]int{}, Issues: []ModuleRecoveryRowIssue{}, IssueSampleLimit: 20},
		}
	}

	for _, scenario := range []struct {
		name               string
		effectiveCursor    string
		effectiveHasColumn bool
		wantRewindIssue    bool
	}{
		{name: "cursor advances", effectiveCursor: `12`, effectiveHasColumn: true},
		{name: "cursor is preserved", effectiveCursor: `10`, effectiveHasColumn: true},
		{name: "older package would rewind cursor", effectiveCursor: `0`, effectiveHasColumn: true, wantRewindIssue: true},
		{name: "legacy package defaults cursor to zero", effectiveCursor: ``, effectiveHasColumn: false, wantRewindIssue: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			effective := createTicketGraph(scenario.effectiveCursor, scenario.effectiveHasColumn)
			current := createTicketGraph(`10`, true)
			inspectCustomerServiceEffectiveRealtimeVersionAndReadCursorContinuity(effective, current)

			if scenario.wantRewindIssue {
				require.Equal(t, 1, effective.Report.IssueCounts["customer_read_cursor_would_rewind"])
			} else {
				require.Zero(t, effective.Report.IssueCounts["customer_read_cursor_would_rewind"])
			}
		})
	}
}
