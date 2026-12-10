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

func Calculate(issueCode string, quantity int, totalGrossValue float64) (*ResultDetails, error) {
	qty := float64(quantity)
	nominalTotal := BondNominalValue * qty

	if totalGrossValue < nominalTotal {
		return nil, ErrInvalidCurrentValue
	}

	maxFeePerBond, err := GetMaxRedemptionFee(issueCode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate a redemption fee: %w", err)
	}

	grossPerBond := totalGrossValue / qty
	grossGainTotal := totalGrossValue - nominalTotal
	grossGainPerBond := grossGainTotal / qty

	feePerBond := maxFeePerBond
	if grossGainPerBond < maxFeePerBond {
		feePerBond = grossGainPerBond
	}

	taxPerBond := (grossGainPerBond - feePerBond) * TaxRate
	netPerBond := (grossPerBond - feePerBond - taxPerBond)
	netTotal := netPerBond * qty
	var feeToGainRatio float64
	if grossGainPerBond > 0 {
		feeToGainRatio = round2((feePerBond / grossGainPerBond) * 100)
	}

	grossGainAfterFeePerBond := grossGainPerBond - feePerBond
	netGainPerBond := grossGainAfterFeePerBond - taxPerBond

	return &ResultDetails{
		IssueCode:                issueCode,
		GrossPerBond:             round2(grossPerBond),
		GrossGainPerBond:         round2(grossGainPerBond),
		MaxRedemptionFee:         round2(maxFeePerBond),
		ActualRedemptionFee:      round2(feePerBond),
		GrossGainAfterFeePerBond: round2(grossGainAfterFeePerBond),
		NetGainPerBond:           round2(netGainPerBond),
		NetPerBond:               round2(netPerBond),

		NominalTotal:   round2(nominalTotal),
		GrossTotal:     round2(totalGrossValue),
		NetTotal:       round2(netTotal),
		FeeToGainRatio: feeToGainRatio,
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
	IssueCode                string
	GrossPerBond             float64
	GrossGainPerBond         float64
	MaxRedemptionFee         float64
	ActualRedemptionFee      float64
	GrossGainAfterFeePerBond float64
	NetGainPerBond           float64
	NetPerBond               float64

	NominalTotal   float64
	GrossTotal     float64
	NetTotal       float64
	FeeToGainRatio float64
}

func round2(val float64) float64 {
	return math.Round(val*100) / 100
}
