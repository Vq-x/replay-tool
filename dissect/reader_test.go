package dissect

import "testing"

func TestReconcileOperatorSwaps(t *testing.T) {
	tests := []struct {
		name        string
		role        string
		start, want Operator
		swap        bool
	}{
		{"solid snake display name", "SOLID SNAKE", Sens, SolidSnake, true},
		{"solid snake already selected", "SOLID SNAKE", SolidSnake, SolidSnake, false},
		{"solid snake canonical name", "SolidSnake", Ash, SolidSnake, true},
		{"display whitespace and case", " \tsolid \u00a0 snake\n", Grim, SolidSnake, true},
		{"accented name", "JÄGER", Mute, Jager, true},
		{"ordinary swap", "MUTE", Smoke, Mute, true},
		{"unchanged operator", "ASH", Ash, Ash, false},
		{"unknown name", "UNKNOWN FUTURE OPERATOR", Ash, Ash, false},
		{"punctuation remains unknown", "SOLID-SNAKE", Ash, Ash, false},
		{"empty name", "", Ash, Ash, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &Reader{Header: Header{Players: []Player{{
				Username: "player", RoleName: tc.role, Operator: tc.start,
			}}}}
			r.reconcileOperatorSwaps()
			p := r.Header.Players[0]
			if p.Operator != tc.want {
				t.Fatalf("operator = %v, want %v", p.Operator, tc.want)
			}
			if tc.swap {
				if p.InitialOperator != tc.start {
					t.Fatalf("initial operator = %v, want %v", p.InitialOperator, tc.start)
				}
				if len(r.MatchFeedback) != 1 {
					t.Fatalf("swap feedback count = %d, want 1", len(r.MatchFeedback))
				}
				event := r.MatchFeedback[0]
				if event.Type != OperatorSwap || event.Username != "player" || event.Operator != tc.want {
					t.Fatalf("unexpected swap event: %+v", event)
				}
			} else if p.InitialOperator != 0 || len(r.MatchFeedback) != 0 {
				t.Fatal("unchanged or unknown operator must not create a swap")
			}
			// Reconciliation must be idempotent, preserving initial selection.
			initial, eventCount := p.InitialOperator, len(r.MatchFeedback)
			r.reconcileOperatorSwaps()
			if r.Header.Players[0].InitialOperator != initial || len(r.MatchFeedback) != eventCount {
				t.Fatal("repeat reconciliation changed initial operator or added feedback")
			}
		})
	}
}

func TestOperatorNameKeysAreUnique(t *testing.T) {
	seen := make(map[string]Operator)
	for op, name := range _Operator_map {
		key := operatorNameKey(name)
		if previous, exists := seen[key]; exists && previous != op {
			t.Fatalf("normalized name %q collides for %v and %v", key, previous, op)
		}
		seen[key] = op
	}
}
