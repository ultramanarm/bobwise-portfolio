// Package recommend implements transparent deterministic heuristics, not combat simulation.
package recommend

import (
	"bobwise/internal/model"
	"fmt"
	"sort"
	"strings"
)

func Evaluate(s model.State, mode string, synthetic bool, sequence int) model.Frame {
	return evaluate(s, mode, synthetic, sequence, synthetic && (mode == "demo" || mode == "replay"))
}

// Observe emits diagnostics for the snapshot without evaluating actions or purchases.
func Observe(s model.State, mode string, synthetic bool, sequence int) model.Frame {
	return evaluate(s, mode, synthetic, sequence, false)
}

func evaluate(s model.State, mode string, synthetic bool, sequence int, rankExamples bool) model.Frame {
	f := model.Frame{SchemaVersion: 1, Mode: mode, Synthetic: synthetic, Status: "Observing", State: s, Sequence: sequence, Recommendations: []model.Recommendation{}, Missing: []string{}, Warnings: []string{}}
	if synthetic {
		f.Status = "Synthetic replay"
		f.Warnings = append(f.Warnings, "Synthetic fixture; this is not live-game evidence.")
	}
	if rankExamples {
		f.Warnings = append(f.Warnings, "Heuristic rankings, not win probabilities. Opponent boards, future rolls and combat outcomes are not predicted.", "Unsupported strategic mechanics: arbitrary card-text effects, hero powers, tavern spells, quests, trinkets, anomalies, Timewarped cards and Dark Gifts.")
	}
	if s.GameBuild == "" {
		f.Missing = append(f.Missing, "exact game build")
	}
	if s.CardBuild == "" {
		f.Missing = append(f.Missing, "versioned card data")
	}
	mismatch := s.GameBuild != "" && s.CardBuild != "" && s.GameBuild != s.CardBuild
	if mismatch {
		f.Warnings = append(f.Warnings, "Patch mismatch: recommendations suppressed.")
	}
	if s.Gold == nil {
		f.Missing = append(f.Missing, "available gold")
	}
	if s.HandCapacity == nil {
		f.Missing = append(f.Missing, "hand capacity")
	}
	if s.BoardCapacity == nil {
		f.Missing = append(f.Missing, "board capacity")
	}
	if s.Turn == nil {
		f.Missing = append(f.Missing, "turn")
	}
	if s.Tier == nil {
		f.Missing = append(f.Missing, "tavern tier")
	}
	if s.LevelCost == nil {
		f.Missing = append(f.Missing, "upgrade cost (level advice unavailable)")
	}
	if s.RollCost == nil {
		f.Missing = append(f.Missing, "refresh cost (roll advice unavailable)")
	}
	if s.FreezeCost == nil || s.Frozen == nil {
		f.Missing = append(f.Missing, "freeze state/cost (freeze advice unavailable)")
	}
	if !s.Complete {
		f.Missing = append(f.Missing, "complete board, hand and shop snapshot")
	}
	if s.Phase != "recruit" {
		f.Missing = append(f.Missing, "confirmed recruit phase")
	}
	if s.Mode != "solo" {
		f.Warnings = append(f.Warnings, "Unsupported or unconfirmed mode: only Solo Battlegrounds is supported.")
	}
	f.Warnings = append(f.Warnings, s.Unsupported...)
	unknownZones := s.Board == nil || s.Hand == nil || s.Shop == nil
	if unknownZones {
		f.Missing = append(f.Missing, "explicit board, hand and shop arrays (null is unknown)")
	}
	globalIDs := map[int]bool{}
	duplicateIDs := false
	for _, zone := range [][]model.Unit{s.Board, s.Hand, s.Shop} {
		for _, u := range zone {
			if u.EntityID <= 0 || globalIDs[u.EntityID] {
				duplicateIDs = true
			}
			globalIDs[u.EntityID] = true
		}
	}
	if duplicateIDs {
		f.Warnings = append(f.Warnings, "Invalid or repeated entity ID across zones; advice suppressed.")
	}
	blocked := unknownZones || duplicateIDs || mismatch || s.GameBuild == "" || s.CardBuild == "" || !s.Complete || s.Gold == nil || s.HandCapacity == nil || s.BoardCapacity == nil || s.Phase != "recruit" || s.Mode != "solo" || len(s.Unsupported) > 0
	seen := map[int]bool{}
	for _, u := range s.Shop {
		if seen[u.EntityID] {
			f.Warnings = append(f.Warnings, "Duplicate shop entity; recommendations suppressed.")
			blocked = true
		}
		seen[u.EntityID] = true
		if u.Type == "MINION" && (u.Attack == nil || u.Health == nil) {
			f.Missing = append(f.Missing, fmt.Sprintf("current stats for shop entity %d", u.EntityID))
		}
		if u.Cost == nil {
			f.Missing = append(f.Missing, fmt.Sprintf("purchase cost for shop entity %d", u.EntityID))
		}
		if (u.Cost != nil && *u.Cost < 0) || (u.Attack != nil && *u.Attack < 0) || (u.Health != nil && *u.Health <= 0) {
			f.Warnings = append(f.Warnings, fmt.Sprintf("Invalid cost or stats for shop entity %d.", u.EntityID))
		}
		if u.Name == "" || u.Type == "" {
			f.Warnings = append(f.Warnings, fmt.Sprintf("Unknown card %s (entity %d); skipped.", u.CardID, u.EntityID))
		}
		if len(u.Unsupported) > 0 {
			f.Warnings = append(f.Warnings, fmt.Sprintf("%s: unsupported mechanics: %s", u.Name, strings.Join(u.Unsupported, ", ")))
		}
	}
	if blocked || !rankExamples {
		f.Status = "Advice paused"
		if mode == "live" {
			f.Status = "Live log observation"
		} else if synthetic {
			f.Status = "Synthetic replay · advice paused"
		}
		return f
	}
	if s.GoldEstimated {
		f.Warnings = append(f.Warnings, "Available gold is estimated; advice suppressed.")
		f.Status = "Synthetic replay · advice paused"
		return f
	}
	if *s.Gold < 0 || *s.HandCapacity < 0 || *s.BoardCapacity < 0 || len(s.Hand) > *s.HandCapacity || len(s.Board) > *s.BoardCapacity {
		f.Warnings = append(f.Warnings, "Inconsistent capacities or gold; advice suppressed.")
		f.Status = "Synthetic replay · advice paused"
		return f
	}
	counts := map[string]int{}
	tribes := map[string]int{}
	for _, u := range append(append([]model.Unit{}, s.Board...), s.Hand...) {
		if !u.Golden {
			counts[u.CardID]++
		}
		for _, t := range u.Tribes {
			if t != "ALL" {
				tribes[t]++
			}
		}
	}
	// Buying requires a free hand slot even with a pair/triple. We never assume a triple frees it first.
	fullHand := len(s.Hand) >= *s.HandCapacity
	if fullHand {
		f.Warnings = append(f.Warnings, "Hand full; purchases suppressed until a slot is observed free.")
	}
	allShopEvaluated := true
	for _, u := range s.Shop {
		if !supportedOffer(u) {
			allShopEvaluated = false
			continue
		}
		if fullHand || *u.Cost > *s.Gold {
			continue
		}
		// Each entry is an alternative first purchase, never an affordable multi-buy sequence.
		strength := (float64(*u.Attack) + float64(*u.Health)) / 2
		score := strength
		reason := fmt.Sprintf("Observed %d/%d body", *u.Attack, *u.Health)
		if len(s.Board) >= *s.BoardCapacity {
			score *= 0.35
			reason += " and a full board limits immediate play"
		} else {
			reason += " with an open board slot"
		}
		bestTribe := ""
		bestCount := 0
		for _, t := range u.Tribes {
			if tribes[t] > bestCount {
				bestTribe = t
				bestCount = tribes[t]
			}
		}
		if bestCount > 0 {
			score += float64(bestCount) * 1.4
		}
		if !u.Golden && counts[u.CardID] == 1 {
			score += 3
			reason += ", making a pair"
		} else if !u.Golden && counts[u.CardID] >= 2 {
			score += 8
			reason += ", adding a third ordinary copy"
		} else if bestCount > 0 {
			reason += fmt.Sprintf(", fitting %d existing %s cards", bestCount, strings.ToLower(bestTribe))
		}
		for _, m := range u.Mechanics {
			switch m {
			case "DIVINE_SHIELD":
				score += 3
			case "TAUNT":
				score += 0.5
			case "REBORN":
				score += 2
			}
		}
		if s.Turn != nil && *s.Turn <= 5 {
			score += strength * 0.35
		}
		if s.Turn != nil && *s.Turn >= 9 && bestCount > 0 {
			score += 1.5
		}
		score -= float64(*u.Cost) * 0.5
		if s.LevelCost != nil && *s.LevelCost >= 0 && *s.Gold-*u.Cost < *s.LevelCost {
			score -= 0.75
		}
		reason += fmt.Sprintf(". Costs %d gold, leaving %d.", *u.Cost, *s.Gold-*u.Cost)
		f.Recommendations = append(f.Recommendations, model.Recommendation{EntityID: u.EntityID, CardID: u.CardID, Name: u.Name, Cost: *u.Cost, Score: score, Explanation: reason})
	}
	sort.Slice(f.Recommendations, func(i, j int) bool {
		a, b := f.Recommendations[i], f.Recommendations[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return a.EntityID < b.EntityID
	})
	if len(f.Recommendations) > 3 {
		f.Recommendations = f.Recommendations[:3]
	}
	if len(f.Recommendations) > 0 {
		f.Action = &model.Action{Kind: "buy", Explanation: "Consider the highest-ranked legal purchase; all listed cards are alternative next buys, not a combined sequence."}
	}
	// Freeze can be useful when an observed pair completion is unaffordable. All dependencies are checked.
	if f.Action == nil && s.FreezeCost != nil && *s.FreezeCost == 0 && s.Frozen != nil && !*s.Frozen {
		for _, u := range s.Shop {
			if supportedOffer(u) && *u.Cost > *s.Gold && counts[u.CardID] >= 2 && !u.Golden {
				f.Action = &model.Action{Kind: "freeze", Explanation: "Consider freezing the observed third copy for next turn; the freeze cost is observed as zero. Future gold is not predicted."}
				break
			}
		}
	}
	if f.Action == nil && allShopEvaluated && s.LevelCost != nil && *s.LevelCost >= 0 && *s.LevelCost <= *s.Gold && s.Tier != nil && *s.Tier > 0 && *s.Tier < 6 && len(s.Board) > 0 {
		f.Action = &model.Action{Kind: "level", Explanation: fmt.Sprintf("No supported affordable shop purchase ranks here; upgrading costs %d gold. This is an economy heuristic, not a combat-strength guarantee.", *s.LevelCost)}
	}
	if allShopEvaluated && !fullHand && f.Action == nil && s.RollCost != nil && *s.RollCost >= 0 && *s.RollCost <= *s.Gold {
		f.Action = &model.Action{Kind: "roll", Explanation: fmt.Sprintf("No supported affordable minion is available; a refresh costs %d gold. Unknown shop cards may still be valuable.", *s.RollCost)}
	}

	return f
}

func supportedOffer(u model.Unit) bool {
	return u.Type == "MINION" && u.CardID != "" && u.Name != "" &&
		u.Cost != nil && *u.Cost >= 0 && u.Attack != nil && *u.Attack >= 0 &&
		u.Health != nil && *u.Health > 0 && len(u.Unsupported) == 0
}
