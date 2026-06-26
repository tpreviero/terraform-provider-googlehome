package foyer

import "encoding/json"

// The Foyer API speaks "array-encoded protobuf" over content-type application/json+protobuf:
// each request/response is a JSON array whose positions correspond to protobuf field numbers.
// These builders reproduce the exact shapes the home.google.com web client sends, ported from
// the original Kotlin Http.kt. Using encoding/json (rather than string concatenation) means the
// embedded YAML script is escaped correctly for free.

// insertBody builds the UpsertAutomation request that creates a new automation.
// Shape: [houseID, [ "", null,null,null, "", null,null, [], 2, null,null,null,null,null, [YAML] ], [["script_details.content"]]]
func insertBody(houseID, scriptYAML string) ([]byte, error) {
	inner := []any{
		"", nil, nil, nil, "", nil, nil,
		[]any{}, // status (empty on insert)
		2,
		nil, nil, nil, nil, nil,
		[]any{scriptYAML},
	}
	return json.Marshal([]any{
		houseID,
		inner,
		[]any{[]any{"script_details.content"}},
	})
}

// updateBody builds the UpsertAutomation request that rewrites an existing automation's script.
// Identical to insertBody but with the automation id in slot 0 of the inner array.
func updateBody(houseID, automationID, scriptYAML string) ([]byte, error) {
	inner := []any{
		automationID, nil, nil, nil, "", nil, nil,
		[]any{},
		2,
		nil, nil, nil, nil, nil,
		[]any{scriptYAML},
	}
	return json.Marshal([]any{
		houseID,
		inner,
		[]any{[]any{"script_details.content"}},
	})
}

// enableBody builds the UpsertAutomation request that flips an automation's enabled status.
// Shape: [houseID, [ id, null*6, [[status]], 2 ], [["status.is_enabled"]]]
// status is 1 for enabled, 2 for disabled (best-effort; the web client only ever sends 1).
func enableBody(houseID, automationID string, enabled bool) ([]byte, error) {
	status := 1
	if !enabled {
		status = 2
	}
	inner := []any{
		automationID, nil, nil, nil, nil, nil, nil,
		[]any{[]any{status}},
		2,
	}
	return json.Marshal([]any{
		houseID,
		inner,
		[]any{[]any{"status.is_enabled"}},
	})
}

// deleteBody builds the DeleteAutomation request. Shape: [houseID, automationID]
func deleteBody(houseID, automationID string) ([]byte, error) {
	return json.Marshal([]any{houseID, automationID})
}

// listBody builds the ListAutomations request. Shape: [houseID]
func listBody(houseID string) ([]byte, error) {
	return json.Marshal([]any{houseID})
}
