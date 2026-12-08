package web

import (
	"embed"
	"html/template"
	"io"
	"net/http"
	"os"

	"github.com/w0jtek/pkobp-bonds-net/internal/calculator"
	"github.com/w0jtek/pkobp-bonds-net/internal/xlssource"
)

//go:embed templates/*.html
var templateFS embed.FS

type ResultRow struct {
	SeriesName     string
	GrossAmount    float64
	NetAmount      float64
	Quantity       int
	GrossTotal     float64
	NetTotal       float64
	FeeToGainRatio float64
}

type ImportResultView struct {
	Filename   string
	Rows       []ResultRow
	TotalGross float64
	TotalNet   float64
}

type Server struct {
	tmpl *template.Template
}

func NewServer() (*Server, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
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
	if err := s.tmpl.ExecuteTemplate(w, "import.html", nil); err != nil {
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

	tmpFile, err := os.CreateTemp("", "pkobp-*.xls")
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

	rows, err := xlssource.ReadFile(tmpPath)
	if err != nil {
		http.Error(w, "Błąd odczytu pliku XLS: "+err.Error(), http.StatusBadRequest)
		return
	}

	resultRows := make([]ResultRow, 0, len(rows))
	var totalGross, totalNet float64

	for _, row := range rows {
		details, err := calculator.Calculate(row.IssueCode, row.Quantity, row.CurrentValue)
		if err != nil {
			http.Error(w, "Błąd obliczeń: "+err.Error(), http.StatusInternalServerError)
			return
		}

		grossTotal := details.GrossPerBond * float64(row.Quantity)
		netTotal := details.NetTotal

		totalGross += grossTotal
		totalNet += netTotal

		resultRows = append(resultRows, ResultRow{
			SeriesName:     row.IssueCode,
			GrossAmount:    details.GrossPerBond,
			NetAmount:      details.NetPerBond,
			Quantity:       row.Quantity,
			GrossTotal:     grossTotal,
			NetTotal:       netTotal,
			FeeToGainRatio: details.FeeToGainRatio,
		})
	}

	data := ImportResultView{
		Filename:   header.Filename,
		Rows:       resultRows,
		TotalGross: totalGross,
		TotalNet:   totalNet,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "results.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
