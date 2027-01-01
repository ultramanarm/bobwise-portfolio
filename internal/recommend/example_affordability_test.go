package recommend

import (
	"reflect"
	"slices"
	"testing"

	"bobwise/internal/model"
)

const (
	exampleAdvicePaused = "Synthetic replay · advice paused"
	exampleEstimated    = "Available gold is estimated; advice suppressed."
	exampleInconsistent = "Inconsistent capacities or gold; advice suppressed."
	exampleFullHand     = "Hand full; purchases suppressed until a slot is observed free."
)

func TestExampleAffordabilityRequiresConfirmedGold(t *testing.T) {
	for _, mode := range []string{"demo", "replay"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				action string
				setup  func(*model.State)
			}{
				{"buy", func(s *model.State) { s.Shop = s.Shop[:1] }},
				{"level", func(s *model.State) { s.Shop = []model.Unit{} }},
				{"roll", func(s *model.State) {
					s.Shop = []model.Unit{}
					s.Gold = model.Int(1)
				}},
				{"freeze", func(s *model.State) { s.Gold = model.Int(1) }},
			} {
				t.Run(tc.action, func(t *testing.T) {
					state := demoState(t)
					tc.setup(&state)
					confirmed := Evaluate(state, mode, true, 4)
					if confirmed.Status != "Synthetic replay" || confirmed.Action == nil ||
						confirmed.Action.Kind != tc.action || (len(confirmed.Recommendations) > 0) != (tc.action == "buy") {
						t.Fatalf("confirmed gold did not exercise %s advice: %+v", tc.action, confirmed)
					}
					state.GoldEstimated = true
					want := confirmed
					want.State = state
					want.Status = exampleAdvicePaused
					want.Action = nil
					want.Recommendations = []model.Recommendation{}
					want.Warnings = append(slices.Clone(confirmed.Warnings), exampleEstimated)
					if got := Evaluate(state, mode, true, 4); !reflect.DeepEqual(got, want) {
						t.Fatalf("estimated gold frame = %+v, want %+v", got, want)
					}
				})
			}
		})
	}
}

func TestExampleAffordabilityGoldAndCapacityBoundaries(t *testing.T) {
	for _, mode := range []string{"demo", "replay"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				setup  func(*model.State)
				action string
				status string
				warn   string
			}{
				{"confirmed zero buys for zero", func(s *model.State) {
					s.Gold = model.Int(0)
					s.Shop = s.Shop[:1]
					s.Shop[0].Cost = model.Int(0)
				}, "buy", "Synthetic replay", ""},
				{"missing gold", func(s *model.State) { s.Gold = nil }, "", exampleAdvicePaused, ""},
				{"missing gold remains missing even if estimated", func(s *model.State) {
					s.Gold = nil
					s.GoldEstimated = true
				}, "", exampleAdvicePaused, ""},
				{"estimated gold takes precedence over invalid capacity", func(s *model.State) {
					s.GoldEstimated = true
					s.HandCapacity = model.Int(-1)
				}, "", exampleAdvicePaused, exampleEstimated},
				{"negative gold", func(s *model.State) { s.Gold = model.Int(-1) }, "", exampleAdvicePaused, exampleInconsistent},
				{"negative hand capacity", func(s *model.State) { s.HandCapacity = model.Int(-1) }, "", exampleAdvicePaused, exampleInconsistent},
				{"negative board capacity", func(s *model.State) { s.BoardCapacity = model.Int(-1) }, "", exampleAdvicePaused, exampleInconsistent},
				{"hand overflow", func(s *model.State) {
					s.Hand = []model.Unit{{EntityID: 31, CardID: "SYN_HAND"}}
					s.HandCapacity = model.Int(0)
				}, "", exampleAdvicePaused, exampleInconsistent},
				{"board overflow", func(s *model.State) { s.BoardCapacity = model.Int(len(s.Board) - 1) }, "", exampleAdvicePaused, exampleInconsistent},
				{"valid full hand can still level", func(s *model.State) {
					s.Hand = []model.Unit{{EntityID: 31, CardID: "SYN_HAND"}}
					s.HandCapacity = model.Int(1)
					s.Shop = s.Shop[:1]
				}, "level", "Synthetic replay", exampleFullHand},
			} {
				t.Run(tc.name, func(t *testing.T) {
					state := demoState(t)
					tc.setup(&state)
					got := Evaluate(state, mode, true, 4)
					if got.Status != tc.status || !reflect.DeepEqual(got.State, state) {
						t.Fatalf("status = %q, want %q, or state changed: %+v", got.Status, tc.status, got.State)
					}
					for _, warning := range []string{exampleEstimated, exampleInconsistent, exampleFullHand} {
						if slices.Contains(got.Warnings, warning) != (tc.warn == warning) {
							t.Fatalf("unexpected warnings %q, want %q among affordability warnings", got.Warnings, tc.warn)
						}
					}
					if slices.Contains(got.Missing, "available gold") != (state.Gold == nil) {
						t.Fatalf("incorrect gold availability diagnostic: %q", got.Missing)
					}
					if tc.action == "" {
						if got.Action != nil || len(got.Recommendations) != 0 {
							t.Fatalf("unexpected advice: %v, %v", got.Action, got.Recommendations)
						}
						return
					}
					if got.Action == nil || got.Action.Kind != tc.action {
						t.Fatalf("action = %v, want %s", got.Action, tc.action)
					}
					if tc.action == "buy" {
						if len(got.Recommendations) != 1 || got.Recommendations[0].Cost != 0 {
							t.Fatalf("zero gold should permit the observed free buy: %+v", got.Recommendations)
						}
					} else if len(got.Recommendations) != 0 {
						t.Fatalf("full hand should suppress purchases: %+v", got.Recommendations)
					}
				})
			}
		})
	}
}
