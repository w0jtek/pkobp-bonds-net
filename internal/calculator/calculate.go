package calculator

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const TaxRate = float64(0.19)
const BondNominalValue = float64(100)

var ErrInvalidCurrentValue = errors.New("Current value is invalid.")

func Calculate(issueCode string, quantity int, currentValue float64) (*ResultDetails, error) {
	if currentValue < BondNominalValue*float64(quantity) {
		return nil, ErrInvalidCurrentValue
	}

	maxRedemptionFee, err := GetMaxRedemptionFee(issueCode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate a redemption fee: %w", err)
	}
	totalEarn := currentValue - (BondNominalValue * float64(quantity))
	earn := totalEarn / float64(quantity)

	actualRedemptionFee := maxRedemptionFee
	if earn < maxRedemptionFee {
		actualRedemptionFee = earn
	}

	grossPerBond := currentValue / float64(quantity)

	tax := (earn - actualRedemptionFee) * TaxRate
	netPerBond := (grossPerBond - actualRedemptionFee - tax)

	return &ResultDetails{
		MaxRedemptionFee:    round2(maxRedemptionFee),
		ActualRedemptionFee: round2(actualRedemptionFee),
		GrossPerBond:        round2(grossPerBond),
		NetPerBond:          round2(netPerBond),
		NetTotal:            round2(netPerBond * float64(quantity)),
	}, nil
}

func GetMaxRedemptionFee(issueCode string) (float64, error) {
	code := strings.ToUpper(strings.TrimSpace(issueCode))
	if len(code) < 7 {
		return 0, fmt.Errorf("invalid issue code: %q", issueCode)
	}

	bondType := code[:3]
	monthStr := code[3:5]
	yearStr := code[5:7]

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		return 0, fmt.Errorf("invalid month in the issue code %q", issueCode)
	}

	maturityYear2Digit, err := strconv.Atoi(yearStr)
	if err != nil {
		return 0, fmt.Errorf("invalid year in the issue code %q", issueCode)
	}

	issueYear2Digit := maturityYear2Digit - 10
	if issueYear2Digit < 0 {
		issueYear2Digit += 100
	}

	switch bondType {
	case "EDO":
		if issueYear2Digit > 24 || (issueYear2Digit == 24 && month >= 9) {
			return 3.0, nil
		}
		return 2.0, nil
	default:
		return 0, fmt.Errorf("only EDO type is supported: %q", bondType)
	}
}

type ResultDetails struct {
	MaxRedemptionFee    float64
	ActualRedemptionFee float64
	GrossPerBond        float64
	NetPerBond          float64
	NetTotal            float64
}

func round2(val float64) float64 {
	return math.Round(val*100) / 100
}
