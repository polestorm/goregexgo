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
| testy odmian | `internal/parse`, `regex` | drzewa i błędy parsera z pozycją, przypadki przeniesione z goxpath3go i goxsdgo, limity podawane przez wywołującego, równoczesne użycie | 2 |
| korpus QT3 | `TestQT3MatchesRE` (`regex`): `fn/matches.re.xml` pobrany przez `tools/fetch`; cztery inne zestawy w etapie 4 | odmiana XPath na samym silniku; lista znanych porażek `testdata/qt3-matches-re.known` pilnowana w obie strony | 2, 4 |
| korpus XSD | zestaw W3C XML Schema | odmiana XSD | 2, 4 |
| zgodność torów | `TestTracksAgree`, `TestBackreferenceDifferential` (`internal/exec`) | losowe drzewa: tor bez nawrotów, tor z nawrotami i interpreter wzorcowy (`ref_test.go`, dopasowanie wprost z definicji na drzewie) dają te same pozycje; dla drzew z odwołaniami tor z nawrotami i interpreter | 3 |
| fuzzing | `FuzzTracks` (`internal/exec`): to samo porównanie na drzewach z bajtów wejścia; `FuzzMatch` (`internal/exec`): drzewo z bajtów wejścia, kompilacja i dopasowanie; `FuzzParse` (`internal/parse`); `FuzzCompileMatch` (`regex`): obie odmiany, spójność `MatchString` z `FindAll`, pozycje na granicach znaków | brak paniki, zgodność z wyrocznią, zgodność obu sposobów kompilacji liczników, błąd budżetu tylko przy koszcie ponad limit | 1 |

## Pomiary

| Data | Commit | Co | Wynik | Sposób |
|---|---|---|---|---|
| 2026-12-14 | drzewo robocze etapu 0, na `779ed84` | testy projektu, Go 1.26.6, darwin/arm64 | przechodzą; wymagania: 4 przyjęte, 37 szkiców | `go test ./...` |
| 2026-12-14 | drzewo robocze etapu 1, na `df45f2f` | wszystkie testy, Go 1.26.6, darwin/arm64 | przechodzą; wymagania: 19 przyjętych, 26 szkiców | `go test ./...` |
| 2026-12-14 | jw. | test różnicowy z `regexp`: 30 000 drzew × 4 napisy (zarodek domyślny) oraz po 150 000 drzew na zarodkach 1–5 | zero różnic poza opisanymi w `differences.md` | `go test ./internal/exec`; `GOREGEXGO_SEED=n GOREGEXGO_CASES=150000 go test ./internal/exec -run TestDifferential` |
| 2026-12-14 | jw. | `FuzzMatch`, krótki przebieg lokalny: MacBook Air M4, 2 procesy, 100 s, z instrumentacją pokrycia | 4 356 073 wykonania, bez znaleziska; wcześniejszy przebieg (29 s) dał jedno wejście zgodne z kontraktem budżetu (ADR 0002), zostało jako ziarno | `go test ./internal/exec -run '^$' -fuzz FuzzMatch -fuzztime 100s -parallel 2` |
| 2026-12-14 | `f60c400` | test różnicowy, zarodek 4, 150 000 drzew (powtórka po poprawce testu dla drzew, których wymuszone liczniki przekraczają limit zagnieżdżenia) | zero różnic | `GOREGEXGO_SEED=4 GOREGEXGO_CASES=150000 go test ./internal/exec -run TestDifferential` |
| 2026-12-14 | drzewo robocze etapu 2, na `f60c400` | wszystkie testy, Go 1.26.6, darwin/arm64 | przechodzą | `go test ./...`, `go -C tools/fetch test ./...` |
| 2026-12-14 | jw. | `fn/matches.re.xml` (QT3, commit `201a6e4`) na samym silniku | 1 009 przypadków, 1 002 dotyczą XPath 3.1 z XSD 1.1; 984 przechodziły, 18 wymagało odwołań wstecznych (etap 3) | `go -C tools/fetch run . -root ../..`, potem `go test ./regex -run TestQT3MatchesRE -v` |
| 2026-12-14 | jw. | czas do błędu `budget` w zależności od `MaxStates`; MacBook Air M4, jeden wątek, najlepszy z 3 | 4 096: 0,08 s; 8 192: 0,32 s; 16 384: 1,33 s; 32 768: 5,46 s; 65 536: 22,3 s; `(a|aa)*b` na 2 000 000 znaków: 0,12 s | `GOREGEXGO_MEASURE=1 go test ./regex -run TestMeasureStateLimit -v` |
| 2026-12-14 | jw. | krótkie przebiegi lokalne fuzzerów, MacBook Air M4, 2 procesy, z instrumentacją pokrycia | `FuzzParse` 60 s: 947 383 wykonania; `FuzzCompileMatch` 90 s: 5 278 889 wykonań; bez znalezisk | `go test ./internal/parse -run '^$' -fuzz FuzzParse -fuzztime 60s -parallel 2`; `go test ./regex -run '^$' -fuzz FuzzCompileMatch -fuzztime 90s -parallel 2` |
| 2026-12-14 | drzewo robocze etapu 3, na `aca5ffe` | wszystkie testy, także `-race -short`, Go 1.26.6, darwin/arm64 | przechodzą | `go test ./...`, `go test -race -short ./...` |
| 2026-12-14 | jw. | `fn/matches.re.xml` na samym silniku, z odwołaniami wstecznymi | 1 002 z 1 002 dotyczących XPath 3.1; lista znanych porażek pusta | `go test ./regex -run TestQT3MatchesRE -v` |
| 2026-12-14 | jw. | zgodność torów i interpretera wzorcowego oraz test różnicowy z `regexp`: zarodek domyślny (30 000 drzew × 4 napisy) i zarodki 1–3 po 150 000 drzew, bez odwołań i z odwołaniami | zero różnic. Pierwszy przebieg tego testu znalazł odstępstwa toru bez nawrotów z etapu 1 w pętlach o pustym ciele; poprawione (ADR 0004, uzupełnienie) | `GOREGEXGO_SEED=n GOREGEXGO_CASES=150000 go test ./internal/exec -run 'TestTracksAgree\|TestBackreferenceDifferential\|TestDifferential'` |
| 2026-12-14 | jw. | czas do wyczerpania domyślnego budżetu 16 777 216 kroków; MacBook Air M4, najlepszy z 3 | `(a\|aa)+\1b`: 0,05 s; `(a*)*\1b`: 0,05 s; `(\w+)\1+$` z flagą `i`: 0,02 s | `GOREGEXGO_MEASURE=1 go test ./regex -run TestMeasureStepBudget -v` |
| 2026-12-14 | jw. | tor bez nawrotów, milion znaków, brak dopasowania | `^a*b` 0,03 s; `^(a\|aa)*b` 0,06 s; `^(a*)*b` 0,26 s; `^((a*)+)+b` 1,45 s | jw. |
| 2026-12-14 | jw. | krótkie przebiegi lokalne fuzzerów, 2 procesy, z instrumentacją | `FuzzTracks` 100 s: 7 215 570 wykonań, bez znalezisk; `FuzzCompileMatch` 60 s: 4 706 259, bez znalezisk; `FuzzMatch` 15 s: jedno wejście, błąd testu, nie silnika (`budget` w `Full` przy koszcie ponad limit stanów obniżony w ADR 0003; test przyjmował go tylko w `Search`), zostało jako ziarno; po poprawce testu 90 s: 3 920 106, bez znalezisk | `go test ./internal/exec -run '^$' -fuzz FuzzTracks -fuzztime 100s -parallel 2` itd. |
