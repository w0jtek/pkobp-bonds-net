package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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

	RowsJSON     string
	TargetAmount string
	Basis        string
	Plan         *calculator.WithdrawalPlan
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
	mux.HandleFunc("/plan", s.handlePlan)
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

	data, _, err := buildPageView(header.Filename, rows)
	if err != nil {
		http.Error(w, "Błąd obliczeń: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Dozwolona tylko metoda POST", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	filename := r.FormValue("filename")
	rowsJSON := r.FormValue("rows_json")
	rawTarget := strings.TrimSpace(r.FormValue("target"))
	basisRaw := r.FormValue("basis")

	var rows []source.BondRow
	if err := json.Unmarshal([]byte(rowsJSON), &rows); err != nil {
		http.Error(w, "Nieprawidłowe dane portfela: "+err.Error(), http.StatusBadRequest)
		return
	}

	normalizedTarget := strings.ReplaceAll(strings.ReplaceAll(rawTarget, " ", ""), ",", ".")
	target, err := strconv.ParseFloat(normalizedTarget, 64)
	if err != nil || target <= 0 {
		http.Error(w, "Podaj poprawną dodatnią kwotę docelową", http.StatusBadRequest)
		return
	}

	basis := calculator.BasisNet
	if basisRaw == string(calculator.BasisGross) {
		basis = calculator.BasisGross
	}

	data, candidates, err := buildPageView(filename, rows)
	if err != nil {
		http.Error(w, "Błąd obliczeń: "+err.Error(), http.StatusInternalServerError)
		return
	}

	plan := calculator.PlanWithdrawal(candidates, target, basis)
	data.TargetAmount = rawTarget
	data.Basis = string(basis)
	data.Plan = &plan

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildPageView(filename string, rows []source.BondRow) (ImportResultView, []calculator.WithdrawalCandidate, error) {
	resultRows := make([]ResultRow, 0, len(rows))
	candidates := make([]calculator.WithdrawalCandidate, 0, len(rows))
	var totalNominal, totalGross, totalNet float64

	for _, row := range rows {
		details, err := calculator.Calculate(row.IssueCode, row.Quantity, row.CurrentValue)
		if err != nil {
			return ImportResultView{}, nil, err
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

		candidates = append(candidates, calculator.WithdrawalCandidate{
			IssueCode:           row.IssueCode,
			RedemptionDate:      row.RedemptionDate,
			Quantity:            row.Quantity,
			GrossPerBond:        details.GrossPerBond,
			NetPerBond:          details.NetPerBond,
			ActualRedemptionFee: details.ActualRedemptionFee,
			FeeToGainRatio:      details.FeeToGainRatio,
		})
	}

	rawJSON, err := json.Marshal(rows)
	if err != nil {
		return ImportResultView{}, nil, err
	}

	return ImportResultView{
		Filename:     filename,
		Rows:         resultRows,
		TotalNominal: totalNominal,
		TotalGross:   totalGross,
		TotalNet:     totalNet,
		RowsJSON:     string(rawJSON),
		Basis:        string(calculator.BasisNet),
	}, candidates, nil
}
