package calculator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/w0jtek/pkobp-bonds-net/internal/calculator"
)

func TestCalculate(t *testing.T) {
	// 1. Zysk (10 zł/szt.) większy niż opłata (2 zł/szt.) -> stosunek 20%
	details, err := calculator.Calculate("EDO1232", 2, 220)
	require.NoError(t, err)

	assert.Equal(t, 2.0, details.MaxRedemptionFee)
	assert.Equal(t, 2.0, details.ActualRedemptionFee)
	assert.Equal(t, 110.0, details.GrossPerBond)
	assert.Equal(t, 106.48, details.NetPerBond)
	assert.Equal(t, 212.96, details.NetTotal)
	assert.InDelta(t, 20.0, details.FeeToGainRatio, 1e-9)

	// 2. Zysk (1 zł/szt.) mniejszy niż maksymalna opłata (3 zł/szt.) -> opłata ograniczona do 1 zł, stosunek 100%
	details, err = calculator.Calculate("EDO1135", 2, 202)
	require.NoError(t, err)

	assert.Equal(t, 3.0, details.MaxRedemptionFee)
	assert.Equal(t, 1.0, details.ActualRedemptionFee)
	assert.Equal(t, 101.0, details.GrossPerBond)
	assert.Equal(t, 100.0, details.NetPerBond)
	assert.Equal(t, 200.0, details.NetTotal)
	assert.InDelta(t, 100.0, details.FeeToGainRatio, 1e-9)

	// 3. Brak zysku ponad wartość nominalną -> FeeToGainRatio == 0 bez dzielenia przez zero
	details, err = calculator.Calculate("EDO1232", 2, 200)
	require.NoError(t, err)

	assert.Equal(t, 2.0, details.MaxRedemptionFee)
	assert.Equal(t, 0.0, details.ActualRedemptionFee)
	assert.Equal(t, 100.0, details.GrossPerBond)
	assert.Equal(t, 100.0, details.NetPerBond)
	assert.Equal(t, 200.0, details.NetTotal)
	assert.InDelta(t, 0.0, details.FeeToGainRatio, 1e-9)

	// 4. Kwota łączna poniżej wartości nominalnej -> ErrInvalidCurrentValue
	_, err = calculator.Calculate("EDO1232", 2, 199.99)
	require.Error(t, err)
	assert.ErrorIs(t, err, calculator.ErrInvalidCurrentValue)
}

func TestGetMaxRedemptionFee(t *testing.T) {
	tests := []struct {
		name      string
		issueCode string
		wantFee   float64
		wantErr   bool
	}{
		// --- Przykłady poprawne: Opłata 2.00 zł (przed wrześniem 2024 r.) ---
		{
			name:      "EDO kupione w 2021 r. (wykup 12/2031) -> 2.00 zł",
			issueCode: "EDO1231",
			wantFee:   2.0,
			wantErr:   false,
		},
		{
			name:      "EDO z pliku zlecenia (wykup 12/2032) -> 2.00 zł",
			issueCode: "EDO1232",
			wantFee:   2.0,
			wantErr:   false,
		},
		{
			name:      "Granica dolna nowej opłaty: sierpień 2024 r. (wykup 08/2034) -> 2.00 zł",
			issueCode: "EDO0834",
			wantFee:   2.0,
			wantErr:   false,
		},

		// --- Przykłady poprawne: Opłata 3.00 zł (od września 2024 r.) ---
		{
			name:      "Granica górna nowej opłaty: wrzesień 2024 r. (wykup 09/2034) -> 3.00 zł",
			issueCode: "EDO0934",
			wantFee:   3.0,
			wantErr:   false,
		},
		{
			name:      "EDO z 2025 r. (wykup 09/2035) -> 3.00 zł",
			issueCode: "EDO0935",
			wantFee:   3.0,
			wantErr:   false,
		},
		{
			name:      "EDO z 2026 r. (wykup 05/2036) -> 3.00 zł",
			issueCode: "EDO0536",
			wantFee:   3.0,
			wantErr:   false,
		},

		// --- Normalizacja wejścia ---
		{
			name:      "Kombinacja małych liter i spacji na końcach",
			issueCode: "  edo0934  ",
			wantFee:   3.0,
			wantErr:   false,
		},

		// --- Przypadki błędne (validation errors) ---
		{
			name:      "Zbyt krótki kod serii",
			issueCode: "EDO12",
			wantFee:   0,
			wantErr:   true,
		},
		{
			name:      "Błędny miesiąc (00)",
			issueCode: "EDO0032",
			wantFee:   0,
			wantErr:   true,
		},
		{
			name:      "Błędny miesiąc (13)",
			issueCode: "EDO1332",
			wantFee:   0,
			wantErr:   true,
		},
		{
			name:      "Niecyfrowy miesiąc",
			issueCode: "EDOXX32",
			wantFee:   0,
			wantErr:   true,
		},
		{
			name:      "Niecyfrowy rok",
			issueCode: "EDO12YY",
			wantFee:   0,
			wantErr:   true,
		},
		{
			name:      "Inny typ obligacji (np. OTS - 3 miesięczne)",
			issueCode: "OTS0524",
			wantFee:   0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFee, err := calculator.GetMaxRedemptionFee(tt.issueCode)

			if (err != nil) != tt.wantErr {
				t.Fatalf("GetMaxRedemptionFee(%q) error = %v, wantErr %v", tt.issueCode, err, tt.wantErr)
			}

			if !tt.wantErr && gotFee != tt.wantFee {
				t.Errorf("GetMaxRedemptionFee(%q) gotFee = %v, want %v", tt.issueCode, gotFee, tt.wantFee)
			}
		})
	}
}
