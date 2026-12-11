package jsonsource

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/w0jtek/pkobp-bonds-net/internal/source"
)

type pkoAccountResponse struct {
	AccountState struct {
		SecurityBalances []struct {
			Balance        int     `json:"balance"`
			CurrentValue   float64 `json:"currentValue"`
			ShortName      *string `json:"shortName"`
			RedemptionDate *string `json:"redemptionDate"`
		} `json:"securityBalances"`
	} `json:"accountState"`
}

func ReadFile(filePath string) ([]source.BondRow, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var resp pkoAccountResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse json: %w", err)
	}

	var rows []source.BondRow
	for i, item := range resp.AccountState.SecurityBalances {
		if item.ShortName == nil || strings.TrimSpace(*item.ShortName) == "" {
			continue
		}
		if item.Balance <= 0 {
			continue
		}

		redemption := ""
		if item.RedemptionDate != nil {
			redemption = *item.RedemptionDate
		}

		rows = append(rows, source.BondRow{
			LineNumber:     i + 1,
			IssueCode:      strings.TrimSpace(*item.ShortName),
			Quantity:       item.Balance,
			CurrentValue:   item.CurrentValue,
			RedemptionDate: redemption,
		})
	}

	return rows, nil
}
