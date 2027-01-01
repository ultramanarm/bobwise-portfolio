package recommend_test

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"bobwise/internal/model"
	"bobwise/internal/recommend"
)

type heldoutData struct {
	BaseState         map[string]json.RawMessage
	LegalityScenarios []heldoutLegalityScenario
	StrategyScenarios []heldoutStrategyScenario
}

type heldoutLegalityScenario struct {
	Name               string
	StatePatch         map[string]json.RawMessage
	AllowedOfferIDs    []int
	PurchaseCount      int
	AllowedActions     []string
	RequiresDiagnostic bool
}

type heldoutStrategyScenario struct {
	Name           string
	StatePatch     map[string]json.RawMessage
	ReviewQuestion string
}

func loadHeldout(t *testing.T) heldoutData {
	t.Helper()
	file, err := os.Open("../../tests/heldout/recommendation.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var data heldoutData
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		t.Fatal(err)
	}
	if len(data.BaseState) == 0 || len(data.LegalityScenarios) == 0 || len(data.StrategyScenarios) == 0 {
		t.Fatal("held-out fixture requires a base state and both scenario lists")
	}
	return data
}

func heldoutState(t *testing.T, data heldoutData, patch map[string]json.RawMessage) model.State {
	t.Helper()
	values := make(map[string]json.RawMessage, len(data.BaseState))
	for name, value := range data.BaseState {
		values[name] = value
	}
	for name, value := range patch {
		if _, exists := values[name]; !exists {
			t.Fatalf("unknown state key %q", name)
		}
		values[name] = value
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	var state model.State
	decoder := json.NewDecoder(strings.NewReader(string(encoded)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestHeldOutPurchaseLegality(t *testing.T) {
	data := loadHeldout(t)
	healthy := recommend.Evaluate(heldoutState(t, data, nil), "replay", true, 1)
	for _, scenario := range data.LegalityScenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			state := heldoutState(t, data, scenario.StatePatch)
			frame := recommend.Evaluate(state, "replay", true, 1)
			if got := len(frame.Recommendations); got != scenario.PurchaseCount || got > 3 {
				t.Errorf("got %d purchase alternatives, want %d (at most 3): %+v", got, scenario.PurchaseCount, frame.Recommendations)
			}
			assertObservedPurchases(t, state, frame.Recommendations, scenario.AllowedOfferIDs)
			if frame.Action != nil {
				if !slices.Contains(scenario.AllowedActions, frame.Action.Kind) {
					t.Errorf("got advice %q, allowed kinds are %v", frame.Action.Kind, scenario.AllowedActions)
				}
				if strings.TrimSpace(frame.Action.Explanation) == "" {
					t.Errorf("advice %q has no explanation", frame.Action.Kind)
				}
				if frame.Action.Kind == "buy" && len(frame.Recommendations) == 0 {
					t.Error("buy advice has no eligible ranked offer")
				}
			}
			if scenario.RequiresDiagnostic && !heldoutDiagnostic(frame, healthy) {
				t.Errorf("condition needs a specific missing-data or warning diagnostic, got status %q with warnings %v", frame.Status, frame.Warnings)
			}
		})
	}
}

func heldoutDiagnostic(frame, healthy model.Frame) bool {
	for _, missing := range frame.Missing {
		if strings.TrimSpace(missing) != "" && !slices.Contains(healthy.Missing, missing) {
			return true
		}
	}
	for _, warning := range frame.Warnings {
		if strings.TrimSpace(warning) != "" && !slices.Contains(healthy.Warnings, warning) {
			return true
		}
	}
	return false
}

func assertObservedPurchases(t *testing.T, state model.State, purchases []model.Recommendation, allowed []int) {
	t.Helper()
	observed := make(map[int]model.Unit, len(state.Shop))
	for _, unit := range state.Shop {
		observed[unit.EntityID] = unit
	}
	seen := make(map[int]bool, len(purchases))
	for _, purchase := range purchases {
		unit, exists := observed[purchase.EntityID]
		if !exists || !slices.Contains(allowed, purchase.EntityID) {
			t.Errorf("purchase %+v does not reference an eligible observed offer %v", purchase, allowed)
			continue
		}
		if seen[purchase.EntityID] {
			t.Errorf("purchase repeats shop entity %d", purchase.EntityID)
		}
		seen[purchase.EntityID] = true
		if purchase.CardID != unit.CardID || purchase.Name != unit.Name {
			t.Errorf("purchase %+v differs from the observed shop identity %+v", purchase, unit)
		}
		if unit.Cost == nil || purchase.Cost != *unit.Cost || purchase.Cost < 0 || state.Gold == nil || purchase.Cost > *state.Gold {
			t.Errorf("purchase has invalid cost %d for the supplied offer and gold", purchase.Cost)
		}
		if state.HandCapacity == nil || len(state.Hand) >= *state.HandCapacity {
			t.Errorf("purchase %d requires an open, observed hand slot", purchase.EntityID)
		}
		if math.IsNaN(purchase.Score) || math.IsInf(purchase.Score, 0) || strings.TrimSpace(purchase.Explanation) == "" {
			t.Errorf("purchase %d needs a finite heuristic score and an explanation", purchase.EntityID)
		}
	}
}

func TestHeldOutDeterministicEvaluation(t *testing.T) {
	data := loadHeldout(t)
	state := heldoutState(t, data, nil)
	want := recommend.Evaluate(state, "replay", true, 17)
	if len(want.Recommendations) != 3 {
		t.Fatalf("tie fixture needs three ranked alternatives, got %d", len(want.Recommendations))
	}
	for attempt := 0; attempt < 64; attempt++ {
		got := recommend.Evaluate(heldoutState(t, data, nil), "replay", true, 17)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("same tied shop produced a different frame on attempt %d\nwant: %+v\n got: %+v", attempt+2, want, got)
		}
	}
}

func TestHeldOutStrategyExamples(t *testing.T) {
	data := loadHeldout(t)
	for _, scenario := range data.StrategyScenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			state := heldoutState(t, data, scenario.StatePatch)
			frame := recommend.Evaluate(state, "replay", true, 1)
			t.Log(scenario.ReviewQuestion)
			if len(frame.Recommendations) != len(state.Shop) {
				t.Errorf("want all %d legal examples for human review, got %d", len(state.Shop), len(frame.Recommendations))
			}
			allowed := make([]int, 0, len(state.Shop))
			for _, unit := range state.Shop {
				allowed = append(allowed, unit.EntityID)
			}
			assertObservedPurchases(t, state, frame.Recommendations, allowed)
			for rank, purchase := range frame.Recommendations {
				t.Logf("%d. %s (%.2f): %s", rank+1, purchase.Name, purchase.Score, purchase.Explanation)
			}
		})
	}
}
