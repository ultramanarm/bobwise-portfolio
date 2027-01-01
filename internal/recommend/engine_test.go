package recommend

import (
	"bobwise/internal/model"
	"encoding/json"
	"os"
	"testing"
)

func demoState(b testing.TB) model.State {
	b.Helper()
	raw, e := os.ReadFile("../../fixtures/demo.jsonl")
	if e != nil {
		b.Fatal(e)
	}
	var x struct {
		State model.State `json:"state"`
	}
	for i, c := range raw {
		if c == '\n' {
			raw = raw[:i]
			break
		}
	}
	if e = json.Unmarshal(raw, &x); e != nil {
		b.Fatal(e)
	}
	return x.State
}
func TestFullHandCanStillLevel(t *testing.T) {
	s := demoState(t)
	s.HandCapacity = model.Int(0)
	s.Shop = []model.Unit{}
	f := Evaluate(s, "replay", true, 1)
	if len(f.Recommendations) > 0 || f.Action == nil || f.Action.Kind != "level" {
		t.Fatalf("full hand should still permit observed affordable level: %+v", f)
	}
}
func TestFreeTripleFreezeBeforeGenericRoll(t *testing.T) {
	s := demoState(t)
	s.Gold = model.Int(1)
	f := Evaluate(s, "replay", true, 1)
	if f.Action == nil || f.Action.Kind != "freeze" {
		t.Fatalf("known third copy should offer free freeze: %+v", f)
	}
}
func TestMissingShopStatsDiagnostic(t *testing.T) {
	s := demoState(t)
	for i := range s.Shop {
		s.Shop[i].Attack = nil
	}
	f := Evaluate(s, "replay", true, 1)
	if len(f.Recommendations) > 0 || f.Action != nil {
		t.Fatalf("missing stats should not turn into quality-based level/roll advice: %+v", f)
	}
	if len(f.Missing) == 0 {
		t.Fatal("must show why")
	}
}
func BenchmarkEvaluateSnapshot(b *testing.B) {
	s := demoState(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Evaluate(s, "replay", true, 1)
	}
}

func TestInvalidShopDoesNotTriggerEconomyAdvice(t *testing.T) {
	s := demoState(t)
	for i := range s.Shop {
		s.Shop[i].Attack = model.Int(-1)
		s.Shop[i].Cost = model.Int(-1)
	}
	frame := Evaluate(s, "replay", true, 1)
	if len(frame.Recommendations) != 0 || frame.Action != nil {
		t.Fatalf("invalid observations cannot support purchases or turn advice: %+v", frame)
	}
}
