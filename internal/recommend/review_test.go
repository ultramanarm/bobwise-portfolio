package recommend_test

import (
	"testing"

	"bobwise/internal/recommend"
)

func TestReviewUnknownShopOrInventorySuppressesAdvice(t *testing.T) {
	data := loadHeldout(t)
	for _, zone := range []string{"board", "hand", "shop"} {
		t.Run(zone, func(t *testing.T) {
			s := heldoutState(t, data, nil)
			switch zone {
			case "board":
				s.Board = nil
			case "hand":
				s.Hand = nil
			case "shop":
				s.Shop = nil
			}
			f := recommend.Evaluate(s, "replay", true, 1)
			if len(f.Recommendations) != 0 || f.Action != nil {
				t.Fatalf("unknown %s should suppress advice: %+v, %+v", zone, f.Recommendations, f.Action)
			}
		})
	}
}

func TestReviewEntityCannotOccupyShopAndBoard(t *testing.T) {
	s := heldoutState(t, loadHeldout(t), nil)
	s.Board = append(s.Board, s.Shop[0])
	f := recommend.Evaluate(s, "replay", true, 1)
	if len(f.Recommendations) != 0 || f.Action != nil {
		t.Fatalf("conflicting shop and board memberships should suppress advice: %+v, %+v", f.Recommendations, f.Action)
	}
}
