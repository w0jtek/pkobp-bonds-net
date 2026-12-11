# Kalkulator obligacji skarbowych PKO BP (`pkobp-bonds-net`)

Lokalna aplikacja webowa w Go do obliczania rzeczywistej wartości netto obligacji skarbowych PKO BP przy wcześniejszym wykupie - z uwzględnieniem **rzeczywistej opłaty za przedterminowy wykup** (ograniczonej do wysokości naliczonych odsetek) oraz **19% podatku Belki**.

> **Zakres wspieranych obligacji:** na obecnym etapie aplikacja obsługuje **wyłącznie obligacje EDO** (10-letnie emerytalne obligacje skarbowe). Wsparcie dla kolejnych typów obligacji skarbowych będzie dodawane w przyszłych wersjach.

## Funkcje

- **Import danych z PKO BP:**
  - **JSON / JS (zalecane):** bezpośrednia obsługa odpowiedzi JSON (`accountState.securityBalances`) zapisanej z narzędzi deweloperskich przeglądarki podczas własnej sesji w serwisie obligacji PKO BP (wiersz podsumowania z `shortName: null` jest automatycznie pomijany).
  - **Excel (`.xls`):** obsługa dotychczasowego formatu eksportu arkusza.
- **Szczegółowa kalkulacja dla serii EDO:**
  - wartości jednostkowe (w przeliczeniu na 1 obligację = 100 zł nominału): wartość brutto, zysk brutto, rzeczywista opłata za wykup, zysk po opłacie oraz zysk netto,
  - wartości sumaryczne dla posiadanej liczby sztuk: nominał, wartość brutto, wartość netto oraz wskaźnik **Opłata / zysk** (pomocny przy wyborze serii najbardziej opłacalnych do wcześniejszego wykupu),
  - automatyczne podsumowanie całego portfela w stopce tabeli.
- **Brak zewnętrznych zależności w trakcie działania:** wszystkie szablony HTML są wbudowane w plik wykonywalny (`embed`).

---

## Pobieranie i uruchamianie (gotowe paczki)

Gotowe pliki wykonywalne dla systemów **Linux**, **macOS** oraz **Windows** znajdziesz w zakładce **[Releases](../../releases)**.

### Linux / macOS

1. Pobierz archiwum odpowiednie dla swojego systemu i architektury (np. `darwin_arm64` dla procesorów Apple Silicon M1–M4 lub `darwin_amd64` dla procesorów Intel) i rozpakuj je:
   ```bash
   tar -xzf pkobp-bonds-net_*_darwin_arm64.tar.gz
   chmod +x pkobp-bonds-net-darwin-arm64