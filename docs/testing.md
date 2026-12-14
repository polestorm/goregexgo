# Testy i pomiary

Każda własność, którą obiecujemy, ma test uruchamialny z czystego klonu, a każda liczba ma datę, commit i sposób
pomiaru. Kryteria gotowości v0.1.0: [ADR 0001](adr/0001-scope-and-acceptance.md).

## Warstwy

| Warstwa | Gdzie | Co sprawdza | Od etapu |
|---|---|---|---|
| testy projektu | `internal/project` | pokrycie wymagań, importy biblioteki, pliki modułów, układ katalogu głównego | 0 |
| testy rdzenia | `internal/charset`, `internal/prog`, `internal/exec` | zbiory znaków, kompilacja, limity, dopasowanie bez nawrotów; tor z nawrotami w etapie 3 | 1 |
| test różnicowy | `TestDifferential` (`internal/exec`); wyrocznia: `regexp` z Go | losowe drzewa z ustalonego zarodka: zgodność z wyrocznią, zgodność liczników kopiowanych z licznikami w stanie wątku, liczba stanów na pozycję ≤ koszt programu. Inne drzewa: `GOREGEXGO_SEED`, `GOREGEXGO_CASES` | 1 |
| test czasu | `TestLinearTime` | wzorce złośliwe: liczba kroków (nie zegar) rośnie liniowo i mieści się w (długość + 1) × koszt; błąd budżetu z odwołaniami w etapie 3 | 1, 3 |
| korpus QT3 | `fn/matches.re.xml` i cztery inne zestawy | odmiana XPath | 2, 4 |
| korpus XSD | zestaw W3C XML Schema | odmiana XSD | 2, 4 |
| fuzzing | `FuzzMatch` (`internal/exec`): drzewo z bajtów wejścia, kompilacja i dopasowanie; parsery odmian w etapie 2 | brak paniki, zgodność z wyrocznią, zgodność obu sposobów kompilacji liczników, błąd budżetu tylko przy koszcie ponad limit | 1 |

## Pomiary

| Data | Commit | Co | Wynik | Sposób |
|---|---|---|---|---|
| 2026-12-14 | drzewo robocze etapu 0, na `779ed84` | testy projektu, Go 1.26.6, darwin/arm64 | przechodzą; wymagania: 4 przyjęte, 37 szkiców | `go test ./...` |
| 2026-12-14 | drzewo robocze etapu 1, na `df45f2f` | wszystkie testy, Go 1.26.6, darwin/arm64 | przechodzą; wymagania: 19 przyjętych, 26 szkiców | `go test ./...` |
| 2026-12-14 | jw. | test różnicowy z `regexp`: 30 000 drzew × 4 napisy (zarodek domyślny) oraz po 150 000 drzew na zarodkach 1–5 | zero różnic poza opisanymi w `differences.md` | `go test ./internal/exec`; `GOREGEXGO_SEED=n GOREGEXGO_CASES=150000 go test ./internal/exec -run TestDifferential` |
| 2026-12-14 | jw. | `FuzzMatch`, krótki przebieg lokalny: MacBook Air M4, 2 procesy, 100 s, z instrumentacją pokrycia | 4 356 073 wykonania, bez znaleziska; wcześniejszy przebieg (29 s) dał jedno wejście zgodne z kontraktem budżetu (ADR 0002), zostało jako ziarno | `go test ./internal/exec -run '^$' -fuzz FuzzMatch -fuzztime 100s -parallel 2` |
