package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/w0jtek/pkobp-bonds-net/internal/calculator"
	"github.com/w0jtek/pkobp-bonds-net/internal/jsonsource"
	"github.com/w0jtek/pkobp-bonds-net/internal/source"
	"github.com/w0jtek/pkobp-bonds-net/internal/xlssource"
)

//go:embed templates/*.html
var templateFS embed.FS

type ResultRow struct {
	IssueCode string
	Quantity  int

	GrossPerBond             float64
	GrossGainPerBond         float64
	ActualRedemptionFee      float64
	GrossGainAfterFeePerBond float64
	NetGainPerBond           float64
	NetPerBond               float64

	NominalTotal   float64
	GrossTotal     float64
	NetTotal       float64
	FeeToGainRatio float64
}

type ImportResultView struct {
	Filename     string
	Rows         []ResultRow
	TotalGross   float64
	TotalNet     float64
	TotalNominal float64
}

type Server struct {
	tmpl *template.Template
}

func NewServer() (*Server, error) {
	funcMap := template.FuncMap{
		"pln": func(v float64) string {
			return strings.ReplaceAll(fmt.Sprintf("%.2f zł", v), ".", ",")
		},
		"pct": func(v float64) string {
			return strings.ReplaceAll(fmt.Sprintf("%.2f%%", v), ".", ",")
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{tmpl: tmpl}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/import", s.handleImport)
	return mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Dozwolona tylko metoda POST", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	file, header, err := r.FormFile("plik")
	if err != nil {
		http.Error(w, "Nie udało się odebrać pliku: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".json", ".js", ".xls":
	default:
		http.Error(w, "Nieobsługiwany format pliku (użyj .json, .js lub .xls)", http.StatusBadRequest)
		return
	}

	tmpFile, err := os.CreateTemp("", "pkobp-*"+ext)
	if err != nil {
		http.Error(w, "Błąd tworzenia pliku tymczasowego", http.StatusInternalServerError)
		return
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmpFile, file); err != nil {
		_ = tmpFile.Close()
		http.Error(w, "Błąd zapisu pliku tymczasowego", http.StatusInternalServerError)
		return
	}
	if err := tmpFile.Close(); err != nil {
		http.Error(w, "Błąd zamykania pliku tymczasowego", http.StatusInternalServerError)
		return
	}

	var rows []source.BondRow
	switch ext {
	case ".json", ".js":
		rows, err = jsonsource.ReadFile(tmpPath)
	case ".xls":
		rows, err = xlssource.ReadFile(tmpPath)
	}
	if err != nil {
		http.Error(w, "Błąd odczytu pliku: "+err.Error(), http.StatusBadRequest)
		return
	}

	resultRows := make([]ResultRow, 0, len(rows))
	var totalNominal, totalGross, totalNet float64

	for _, row := range rows {
		details, err := calculator.Calculate(row.IssueCode, row.Quantity, row.CurrentValue)
		if err != nil {
			http.Error(w, "Błąd obliczeń: "+err.Error(), http.StatusInternalServerError)
			return
		}

		totalNominal += details.NominalTotal
		totalGross += details.GrossTotal
		totalNet += details.NetTotal

		resultRows = append(resultRows, ResultRow{
			IssueCode:                row.IssueCode,
			Quantity:                 row.Quantity,
			GrossPerBond:             details.GrossPerBond,
			GrossGainPerBond:         details.GrossGainPerBond,
			ActualRedemptionFee:      details.ActualRedemptionFee,
			GrossGainAfterFeePerBond: details.GrossGainAfterFeePerBond,
			NetGainPerBond:           details.NetGainPerBond,
			NetPerBond:               details.NetPerBond,
			NominalTotal:             details.NominalTotal,
			GrossTotal:               details.GrossTotal,
			NetTotal:                 details.NetTotal,
			FeeToGainRatio:           details.FeeToGainRatio,
		})
	}

	data := ImportResultView{
		Filename:     header.Filename,
		Rows:         resultRows,
		TotalNominal: totalNominal,
		TotalGross:   totalGross,
		TotalNet:     totalNet,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
