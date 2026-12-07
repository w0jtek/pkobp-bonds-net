package main

import (
	"flag"
	"fmt"
	"github.com/w0jtek/pkobp-bonds-net/internal/calculator"
	"github.com/w0jtek/pkobp-bonds-net/internal/xlssource"
)

func main() {
	filePath := flag.String("file", "./xls-files/main.xls", "export file with bond details (.xls)")
	flag.Parse()

	rows, err := xlssource.ReadFile(*filePath)
	if err != nil {
		panic(err)
	}

	var myNetto float64

	for i, row := range rows {
		details, err := calculator.Calculate(row.IssueCode, row.Quantity, row.CurrentValue)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%d: seria = %s; kwota brutto = %.2f; kwota netto = %.2f\n", i, row.IssueCode, details.GrossPerBond, details.NetPerBond)
		myNetto += details.NetTotal
	}
	fmt.Printf("my netto = %.2f\n", myNetto)
}
