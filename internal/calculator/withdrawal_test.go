package calculator

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestPlanWithdrawal_SortsByFeeToGrossAndRedemptionDateTieBreaker(t *testing.T) {
	candidates := []WithdrawalCandidate{
		{
			IssueCode:           "EDO1036",
			RedemptionDate:      "2036-10-02",
			Quantity:            10,
			GrossPerBond:        101.00,
			NetPerBond:          100.00,
			ActualRedemptionFee: 1.00, // 0.99%
		},
		{
			IssueCode:           "EDO0631",
			RedemptionDate:      "2031-06-30", // późniejsza transza tej samej serii
			Quantity:            2,
			GrossPerBond:        148.00,
			NetPerBond:          137.00,
			ActualRedemptionFee: 2.00, // 1.35135%
		},
		{
			IssueCode:           "EDO0631",
			RedemptionDate:      "2031-06-02", // wcześniejsza transza tej samej serii
			Quantity:            3,
			GrossPerBond:        148.00,
			NetPerBond:          137.00,
			ActualRedemptionFee: 2.00, // 1.35135%
		},
		{
			IssueCode:           "EDO0531",
			RedemptionDate:      "2031-05-06",
			Quantity:            5,
			GrossPerBond:        150.00,
			NetPerBond:          138.90,
			ActualRedemptionFee: 2.00, // 1.33333%
		},
	}

	// Cel: 1500 zł netto
	// 1) EDO1036: 10 szt. * 100.00 = 1000.00 (zostaje 500.00)
	// 2) EDO0531: ceil(500 / 138.90) = 4 szt. * 138.90 = 555.60 (pokryte z nadwyżką 55.60)
	plan := PlanWithdrawal(candidates, 1500, BasisNet)
	if len(plan.Picks) != 2 {
		t.Fatalf("expected 2 picks, got %d: %+v", len(plan.Picks), plan.Picks)
	}
	if plan.Picks[0].IssueCode != "EDO1036" || plan.Picks[0].Quantity != 10 {
		t.Fatalf("unexpected first pick: %+v", plan.Picks[0])
	}
	if plan.Picks[1].IssueCode != "EDO0531" || plan.Picks[1].Quantity != 4 {
		t.Fatalf("unexpected second pick: %+v", plan.Picks[1])
	}
	if !almostEqual(plan.Surplus, 55.60) || plan.Shortfall != 0 {
		t.Fatalf("unexpected surplus/shortfall: surplus=%f shortfall=%f", plan.Surplus, plan.Shortfall)
	}

	// Przy większym celu remis na EDO0631 musi wybrać najpierw 2031-06-02, potem 2031-06-30
	fullPlan := PlanWithdrawal(candidates, 2500, BasisNet)
	if len(fullPlan.Picks) != 4 {
		t.Fatalf("expected 4 picks, got %d", len(fullPlan.Picks))
	}
	if fullPlan.Picks[2].RedemptionDate != "2031-06-02" || fullPlan.Picks[3].RedemptionDate != "2031-06-30" {
		t.Fatalf("tie-breaker did not pick earlier redemption date first: %+v, %+v", fullPlan.Picks[2], fullPlan.Picks[3])
	}
}

func TestPlanWithdrawal_GrossBasisAndShortfall(t *testing.T) {
	candidates := []WithdrawalCandidate{
		{
			IssueCode:           "EDO0531",
			RedemptionDate:      "2031-05-06",
			Quantity:            2,
			GrossPerBond:        150.00,
			NetPerBond:          138.90,
			ActualRedemptionFee: 2.00,
		},
	}

	plan := PlanWithdrawal(candidates, 500, BasisGross)
	if !almostEqual(plan.ActualTotal, 300.00) {
		t.Fatalf("expected ActualTotal=300.00, got %f", plan.ActualTotal)
	}
	if !almostEqual(plan.Shortfall, 200.00) {
		t.Fatalf("expected Shortfall=200.00, got %f", plan.Shortfall)
	}
	if plan.Surplus != 0 {
		t.Fatalf("expected Surplus=0, got %f", plan.Surplus)
	}
}
