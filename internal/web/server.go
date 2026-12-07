package web

import (
	"embed"
	"fmt"
	"html"
	"html/template"
	"io"
	"net/http"
	"os"

	"github.com/w0jtek/pkobp-bonds-net/internal/calculator"
	"github.com/w0jtek/pkobp-bonds-net/internal/xlssource"
)

//go:embed templates/import.html
var templateFS embed.FS

type Server struct {
	tmpl *template.Template
}

func NewServer() (*Server, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/import.html")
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

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<h1>Wyniki dla pliku: %s</h1>", html.EscapeString(header.Filename))

	var totalNet float64
	for i, row := range rows {
		details, err := calculator.Calculate(row.IssueCode, row.Quantity, row.CurrentValue)
		if err != nil {
			http.Error(w, "Błąd obliczeń: "+err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "<p>%d. Seria %s — brutto: %.2f zł, netto: %.2f zł (razem: %.2f zł)</p>",
			i+1,
			html.EscapeString(row.IssueCode),
			details.GrossPerBond,
			details.NetPerBond,
			details.NetTotal,
		)
		totalNet += details.NetTotal
	}

	fmt.Fprintf(w, "<h2>Łącznie netto: %.2f zł</h2>", totalNet)
	fmt.Fprintf(w, `<p><a href="/">Wczytaj inny plik</a></p>`)
}
