package calculator

import (
	"math"
	"sort"
)

type WithdrawalBasis string

const (
	BasisNet   WithdrawalBasis = "net"
	BasisGross WithdrawalBasis = "gross"
)

type WithdrawalCandidate struct {
	IssueCode           string
	RedemptionDate      string
	Quantity            int
	GrossPerBond        float64
	NetPerBond          float64
	ActualRedemptionFee float64
	FeeToGainRatio      float64 // w procentach, np. 4.08 dla 4,08%
}

type WithdrawalPick struct {
	IssueCode      string
	RedemptionDate string
	Quantity       int
	Available      int
	FeeToGainRatio float64 // w procentach, np. 4.08 dla 4,08%
	UnitValue      float64
	Subtotal       float64
	GrossSubtotal  float64
	NetSubtotal    float64
	FeeSubtotal    float64
}

type WithdrawalPlan struct {
	TargetAmount float64
	Basis        WithdrawalBasis
	Picks        []WithdrawalPick
	TotalGross   float64
	TotalNet     float64
	TotalFee     float64
	ActualTotal  float64
	Surplus      float64
	Shortfall    float64
}

func PlanWithdrawal(candidates []WithdrawalCandidate, target float64, basis WithdrawalBasis) WithdrawalPlan {
	plan := WithdrawalPlan{
		TargetAmount: target,
		Basis:        basis,
	}
	if target <= 0 || len(candidates) == 0 {
		return plan
	}

	sorted := make([]WithdrawalCandidate, len(candidates))
	copy(sorted, candidates)

	sort.SliceStable(sorted, func(i, j int) bool {
		ri := sorted[i].FeeToGainRatio
		rj := sorted[j].FeeToGainRatio
		if math.Abs(ri-rj) > 1e-12 {
			return ri < rj
		}
		if sorted[i].RedemptionDate != sorted[j].RedemptionDate {
			if sorted[i].RedemptionDate == "" {
				return false
			}
			if sorted[j].RedemptionDate == "" {
				return true
			}
			return sorted[i].RedemptionDate < sorted[j].RedemptionDate
		}
		return sorted[i].IssueCode < sorted[j].IssueCode
	})

	remaining := target
	const eps = 1e-9

	for _, c := range sorted {
		if remaining <= eps {
			break
		}
		if c.Quantity <= 0 {
			continue
		}

		unit := c.NetPerBond
		if basis == BasisGross {
			unit = c.GrossPerBond
		}
		if unit <= 0 {
			continue
		}

		needed := int(math.Ceil((remaining - eps) / unit))
		if needed < 1 {
			needed = 1
		}
		take := needed
		if take > c.Quantity {
			take = c.Quantity
		}

		grossSub := c.GrossPerBond * float64(take)
		netSub := c.NetPerBond * float64(take)
		feeSub := c.ActualRedemptionFee * float64(take)
		sub := unit * float64(take)

		plan.Picks = append(plan.Picks, WithdrawalPick{
			IssueCode:      c.IssueCode,
			RedemptionDate: c.RedemptionDate,
			Quantity:       take,
			Available:      c.Quantity,
			FeeToGainRatio: c.FeeToGainRatio,
			UnitValue:      unit,
			Subtotal:       sub,
			GrossSubtotal:  grossSub,
			NetSubtotal:    netSub,
			FeeSubtotal:    feeSub,
		})

		plan.TotalGross += grossSub
		plan.TotalNet += netSub
		plan.TotalFee += feeSub
		plan.ActualTotal += sub
		remaining -= sub
	}

	if remaining > eps {
		plan.Shortfall = remaining
	} else {
		plan.Surplus = plan.ActualTotal - target
	}

	return plan
}
