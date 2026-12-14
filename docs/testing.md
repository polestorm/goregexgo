# Testy i pomiary

Każda własność, którą obiecujemy, ma test uruchamialny z czystego klonu, a każda liczba ma datę, commit i sposób
pomiaru. Kryteria gotowości v0.1.0: [ADR 0001](adr/0001-scope-and-acceptance.md).

## Warstwy

| Warstwa | Gdzie | Co sprawdza | Od etapu |
|---|---|---|---|
| testy projektu | `internal/project` | pokrycie wymagań, importy biblioteki, pliki modułów, układ katalogu głównego | 0 |
| testy rdzenia | `internal/…` | drzewo, kompilacja, oba tory wykonania | 1 |
| test różnicowy | wyrocznia: `regexp` z Go | zgodność na wspólnym podzbiorze składni | 1 |
| test czasu | wzorce złośliwe | wzrost liniowy bez odwołań wstecznych; błąd budżetu z odwołaniami | 1, 3 |
| korpus QT3 | `fn/matches.re.xml` i cztery inne zestawy | odmiana XPath | 2, 4 |
| korpus XSD | zestaw W3C XML Schema | odmiana XSD | 2, 4 |
| fuzzing | parser każdej odmiany, kompilacja, dopasowanie | brak paniki, zgodność torów, zgodność z wyrocznią | 1 |

## Pomiary

| Data | Commit | Co | Wynik | Sposób |
|---|---|---|---|---|
| 2026-12-14 | drzewo robocze etapu 0, na `779ed84` | testy projektu, Go 1.26.6, darwin/arm64 | przechodzą; wymagania: 4 przyjęte, 37 szkiców | `go test ./...` |
