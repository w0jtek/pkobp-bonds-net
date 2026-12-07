# pkobp-bonds-net

Narzędzie w języku Go do szacowania kwoty netto z obligacji skarbowych na podstawie eksportu `.xls` z PKO BP.

> **Status: Alpha / Beta** — aplikacja już czyta dane i wykonuje obliczenia, ale interfejs WWW oraz obsługa przypadków brzegowych są w trakcie rozwoju. Wyniki traktuj orientacyjnie i zawsze weryfikuj je z dokumentacją emitenta / regulaminem obligacji.

## Funkcjonalności

* Odczyt danych z plików eksportu `.xls` (`internal/xlssource`).
* Obliczanie kwot dla pozycji/serii obligacji (`internal/calculator`).
* Tryb wiersza poleceń (`cmd/cli`) do szybkiego przeliczenia pliku.
* Lokalny serwer WWW (`cmd/web` + `internal/web`) z formularzem wgrania pliku `.xls` i automatycznym otwarciem przeglądarki.

## Struktura projektu

```text
pkobp-bonds-net/
├── cmd/
│   ├── cli/
│   │   └── main.go              # Punkt wejścia CLI
│   └── web/
│       └── main.go              # Punkt wejścia lokalnego serwera WWW
├── internal/
│   ├── calculator/              # Logika obliczeń i testy jednostkowe
│   ├── web/                     # Handlery HTTP i osadzone szablony HTML
│   │   └── templates/
│   │       └── import.html
│   └── xlssource/               # Odczyt plików .xls
├── go.mod
├── go.sum
└── README.md
