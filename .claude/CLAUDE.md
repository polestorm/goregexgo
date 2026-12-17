# goregexgo — instrukcje dla Claude Code

Projekt: **własny silnik wyrażeń regularnych w czystym Go** dla rodziny go*go, niezależny od pakietu `regexp`
z biblioteki standardowej. Skrót roboczy: *regex.

Katalog i repozytorium założone 2026-12-14 w sesji goxpath3go z decyzji właściciela: „utwórz folder i repo
goregexgo, wpisz do niego założenia, zacznę w osobnej sesji realizować *regex”. Zdalne `origin` to `github.com/polestorm/goregexgo`,
**publiczne od 2026-12-15** (decyzja właściciela: „możesz upublicznić repo, zrobić CI”), z tematem `gogo`. Wcześniejsze decyzje właściciela (2026-12-14, `../goxpath3go/docs/adr/open-questions.md`
pkt 8, 12 i 13) są przepisane w `docs/brief.md`.

**Stan (2026-12-14):** ADR 0001, 0002 i 0003 (limity) przyjęte; etap 0 (`df45f2f`) i etap 1 (`f60c400`, rdzeń bez odwołań
wstecznych) zacommitowane i wypchnięte. **Etap 2 zacommitowany i wypchnięty**: `internal/unitab`
(tablice Unicode i znaków nazw XML, generowane przez `tools/gentables`), `internal/parse` (jeden parser dla
odmian XPath 3.1 i XSD 1.0, daje drzewo), publiczny pakiet `regex` (`CompileXPath`, `CompileXSD`, `MatchString`,
`FindAll`, `Groups`, `Parent`, `MatchesEmpty`, `WithLimits`, `*regex.Error`), `tools/fetch` z manifestem
`testdata/sources.json`, test `TestQT3MatchesRE`, fuzzery `FuzzParse` i `FuzzCompileMatch`. ADR 0004 (odwołania wsteczne) przyjęty.
**Etap 3 zacommitowany i wypchnięty**: instrukcja odwołania w `internal/prog`, tor z nawrotami
(`internal/exec/backtrack.go`) z budżetem 2²⁴ kroków na wywołanie i limitem stosu, interpreter wzorcowy w testach
(`ref_test.go`), `TestTracksAgree`, `TestBackreferenceDifferential`, `FuzzTracks`, `Regexp.Backtracks`. QT3:
1 002 z 1 002. Przy okazji poprawiony tor bez nawrotów (pętle o pustym ciele są zawsze pętlami z licznikiem,
zagnieżdżenie do 8; ADR 0004, „Uzupełnienie po implementacji”). CI wstrzymane (odstępstwa niżej). Kampanie:
`FuzzMatch` na `f60c400` na P16 i fuzzery etapu 2 na `aca5ffe` na pgx2 (zlecone 2026-12-14); wyniki do
`docs/test-log.md`. Fuzzery etapu 3 (`FuzzTracks`, `FuzzMatch`, `FuzzCompileMatch`) zlecone po commicie etapu 3. **Etap 4 w toku**: goxpath3go podłączyło wariant (1 343 z 1 343 na pięciu zestawach QT3, drzewo robocze u nich,
czeka na ich commit i nasz tag); po ich zgłoszeniu doszły `MatchStringSteps`/`FindAllSteps` i tańsze liczenie
porównania odwołania (niezacommitowane). goxsdgo zmierzyło wariant w kopii poza repozytorium (zestaw W3C bez różnic w werdyktach); podłączenie czeka na
decyzję właściciela o zależności publicznego repozytorium od prywatnego modułu. Sesje:
XPATH3, XSD (`ListAgents`); ich repozytoriów stąd nie edytujemy.

**Etap 5 w toku** (2026-12-14): ADR 0005 (wydajność) **przyjęty**: automat z tablicą
przejść dla `MatchString` (`internal/exec/dfa.go`, klasy znaków w `internal/prog/classes.go`), kopie liczników do
2 048 instrukcji, przeskok do początku dopasowania (`internal/prog/first.go`), tor z pozycjami bez liczników
(`internal/exec/slim.go`). `tools/bench` + `docs/methodology.md` + `docs/bench/2026-12-14.tsv`: szybciej niż
`regexp` w 29 z 36 pomiarów. Zostaje: duże liczniki
(słownik stanów), fuzzing kandydata, CI, tag. Etap 5 zacommitowany jako `1fd3de3`; fuzzery (`FuzzMatch`, `FuzzTracks`, `FuzzCompileMatch`, `FuzzParse`, po 24 h rdzenia) zlecone na pgx2: `goregexgo-1fd3de3`. Właściciel upubliczni repozytorium, gdy powiemy, że się nadaje.

**Po `1043755`** (porównanie z pięcioma silnikami, ADR 0005 przyjęty): w drzewie roboczym ADR 0006 (proponowany):
znak wymagany (`internal/prog/required.go`), dominacja stanów z licznikami i zbiory liczników w pytaniu „czy
pasuje” (`internal/exec/exec.go`: `visited`, `stepSet`; `statetab.go`). Przypadki `budget` z goxsdgo odpowiadają
teraz liniowo; `FindAll` z dużym licznikiem bez zmian. Po commicie: powtórzyć pomiar `tools/bench` na commicie
i zlecić fuzzing; sesje XPATH3 i XSD powinny zmierzyć jeszcze raz (kroki się zmieniają).

**Stan po `a5f6397`** (2026-12-14 wieczór): ADR 0006 zacommitowany (`a4728be`, uzupełnienie `a5f6397`), **przyjęty
2026-12-15**; pomiar sześciu silników powtórzony na `a4728be`; XPATH3 i XSD potwierdziły brak regresji.
Kampanie do zebrania do `docs/test-log.md`: P16 `goregexgo-c380d13` (do ok. 03:09 15 grudnia), potem P16
`goregexgo-a4728be` (do ok. 15:09), pgx2 `goregexgo-1fd3de3` (do ok. 06:16). Kandydat `a5f6397` zlecony po
jednym fuzzerze (decyzja właściciela z 2026-12-14: dzielić kampanię na stacje, gdy kolejki są długie), start
23:56: M6 `goregexgo-a5f6397` (`FuzzMatch`, 6 proc. × 4 h), E16 `goregexgo-a5f6397-2` (`FuzzTracks`, 10 proc.
× 4 h 48 min; liczy się 5 rdzeni), M4 `goregexgo-a5f6397-3` (`FuzzCompileMatch`, 4 proc. × 6 h), M6
`goregexgo-a5f6397-4` (`FuzzParse`, 6 proc. × 4 h, po pierwszym). Zadanie z kolejki M5 Pro wycofane przed
startem (`queue.sh --drop`).

**Stan 2026-12-15:** ADR 0006 przyjęty (`fbc3aac`). Kampanie `c380d13`, `1fd3de3` i kandydat `a5f6397` (4 × 24 h
rdzenia) zebrane do `docs/test-log.md`, bez znalezisk; biegnie jeszcze P16 `goregexgo-a4728be` (do ok. 15:09).
Szkice wymagań API-005 do API-008, DET-001, DET-003 przyjęte z testami w `regex/api_test.go` (wzorzec API
w `api/regex.txt`, skrót wyników taki sam na darwin/arm64, linux/arm64, linux/amd64, linux/386); XSD-004 zostaje
szkicem. Kod biblioteki bez zmian od `a5f6397`. Do wydania zostaje: upublicznienie, włączenie CI (pierwszy
przebieg na Windows), podpisany tag v0.1.0, wpis w `Projects/polestorm/README.md` i temat `gogo`. Stacja `m4`
tylko na wyraźne `--on m4` (decyzja właściciela z 2026-12-15, globalny `CLAUDE.md`).

**Decyzje z 2026-12-15:** v0.1.0 wychodzi z obecnym kodem (`a5f6397` plus testy i dokumenty), prace nad
szybkością idą do v0.2.0 (`docs/roadmap.md`, „Po v0.1.0”). Cudzych silników nadal nie czytamy, także `regexp`
(właściciel: „ok, nie zaglądamy”). Przed tagiem: zielone CI i powtórzony pomiar `tools/bench` na kodzie wydania
(zrobiony 11:00–11:28 na `0cb6e9e`, `docs/bench/2026-12-15-0cb6e9e.tsv`; README, metodologia i `docs/testing.md`
podmienione). CI zielone na `0cb6e9e` (6 z 6, pierwszy raz Windows); tablice bloków są dwie, wybierane warunkiem
budowania (Go 1.26: Unicode 15.0.0, Go 1.27: 17.0.0). XSD czeka tylko na tag. Kampania P16
`goregexgo-a4728be` zebrana (4 × 24 h rdzenia, bez znalezisk); żadna kampania nie biegnie. **v0.1.0 wydane 2026-12-15** na polecenie właściciela
(podpisany tag, wpis w `Projects/polestorm/README.md`); następne jest v0.2.0 (szybkość, `docs/roadmap.md`).

**v0.2.0 w toku** (od 2026-12-15): ADR 0007: część 1 przyjęta (napisy wymagane zamiast znaków,
`internal/prog/required.go`), część 3 przyjęta (numer stanu automatu jako początek wiersza,
`internal/exec/dfa.go`), część 2 (automat odwrócony) odłożona decyzją właściciela, w `docs/roadmap.md`. `tools/bench` ma 40 pomiarów,
tyle samo zapisany wynik. Punkt 2 planu (`FindAll`): ADR 0008 przyjęty, zrobione
(`internal/prog/single.go`, `internal/exec/single.go`). Punkt 3 (koszt
kompilacji): ADR 0009 przyjęty, zrobione. Kandydat v0.2.0 to `95b75b2` (uzupełnienie
ADR 0008 o kotwice, przyjęte); pełny pomiar na nim zrobiony (`docs/bench/2026-12-15-95b75b2.tsv`), fuzzing
zebrany do `docs/test-log.md`: bez znalezisk w bibliotece, ale `FuzzMatch` przerwał się po 15,2 h rdzenia na
wejściu, które w teście liczyło się ponad 10 s (poprawiony test `check`, kod biblioteki bez zmian); powtórzony
na `2616f5e` (P16, 24 h rdzenia, bez znalezisk); **v0.2.0 wydane 2026-12-16** na polecenie właściciela (podpisany tag, kod biblioteki `95b75b2`); następne v0.3.0 (`docs/roadmap.md`). ADR 0010 i 0011 przyjęte i zrobione (przebieg wstecz dla `FindAll`, `internal/exec/back.go`; `FindAll` liniowy, SAFE-012); **v0.3.0 wydane 2026-12-17** na polecenie właściciela (podpisany tag, kod biblioteki `dd5ee30`, fuzzing 4 × 24 h rdzenia bez znalezisk, pomiar `docs/bench/2026-12-17-dd5ee30.tsv`). goxpath3go czeka na tag, żeby wydać swoje v0.2.0. Każda dalsza zmiana kodu biblioteki: przed kolejnym wydaniem nowy fuzzing i pełny pomiar `tools/bench`.

Zacznij od `docs/adr/0001-scope-and-acceptance.md`, `docs/adr/0002-counters.md`, `docs/adr/0003-limits.md`, `docs/adr/0004-back-references.md`, `docs/adr/0005-performance.md` i `docs/adr/0006-required-character-and-large-counters.md`, potem `docs/roadmap.md`, `docs/provenance.md`,
`docs/adr/open-questions.md`; `docs/brief.md` to założenia sprzed ADR 0001.

## Kryteria gotowości v0.1.0 (skrót ADR 0001)

| # | Kryterium | ROADIE |
|---|---|---|
| 1 | `fn/matches.re.xml`: 1 002 z 1 002 na poziomie silnika | R, O |
| 2 | pięć zestawów QT3 w goxpath3go z wariantem goregexgo: 1 343 z 1 343 | R, I |
| 3 | brak regresji względem wariantu RE2 w goxpath3go i goxsdgo | R |
| 4 | czas liniowy bez odwołań wstecznych, test na wzorcach złośliwych | E |
| 5 | z odwołaniami: wyczerpanie budżetu kroków daje błąd z kodem | D, E |
| 6 | test różnicowy z `regexp`: zero różnic poza spisanymi w `docs/differences.md` | R, O |
| 7 | fuzzing wydania (parsery, kompilacja, dopasowanie), zero otwartych znalezisk | R |
| 8 | brak importu `regexp` i zależności zewnętrznych w kodzie biblioteki (`TestLibraryImports`) | I |
| 9 | ten sam wynik w obrębie wersji biblioteki i wersji Unicode | D |
| 10 | pomiar czasu i pamięci względem `regexp` z metodologią; README mówi, gdzie jesteśmy wolniejsi | O, E |
| 11 | każde wymaganie z `requirements/` ma test (`TestRequirementsCovered`) | R, A |

## Jak pracujemy

- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane (układ katalogu,
  README, ROADIE, Go 1.26, podpisane tagi, czysty rodowód, fuzzing poza Makiem właściciela przez `fuzzboard`,
  dziennik testów, porównania z konkurencją);
- priorytety właściciela dla stosu XML: bezpieczeństwo, szybkość, niezależność (własny kod), walidowalność;
  rozmiar na końcu;
- najpierw test, potem kod; commit i push tylko na prośbę właściciela;
- **czysty rodowód**: piszemy z rekomendacji W3C, norm Unicode i publicznej literatury; **cudzych silników
  wyrażeń regularnych nie czytamy** (lista w `docs/provenance.md`), także artykułów z kodem konkretnej
  implementacji (np. serii o RE2); silniki wolno uruchamiać jako czarną skrzynkę (wyrocznia);
- **`regexp` tylko jako wyrocznia w testach silnika**: kod biblioteki go nie importuje, testy projektu
  (`internal/project`) też go nie używają;
- kod `../goxpath3go` (`internal/xregex`) i `../goxsdgo` (`internal/regex`) wolno czytać i przenosić świadomie
  (własny), z wierszem w `docs/provenance.md`; nie edytujemy ich stąd: prośby do ich sesji.

## Odstępstwa od reguł wspólnych

- **`tools/bench/go.mod` ma `go 1.26.0`, nie `go 1.26`** (2026-12-14): dwaj kandydaci porównania
  (`grafana/regexp`, `go-re2`) wymagają 1.26.0 i polecenie `go` nie przyjmuje wtedy krótszego zapisu. To nadal
  Go 1.26; `TestModuleFiles` dopuszcza ten zapis tylko w `tools/`. Potwierdzone przez właściciela
  2026-12-14 („tak”). `coregex` jest przypięty do v0.12.24, ostatniej wersji dla Go 1.26 (nowsze wymagają 1.27).

- (zakończone) CI było wstrzymane od 2026-12-14 (pytanie 11, wyczerpane minuty konta) do upublicznienia
  repozytorium 2026-12-15; workflow `test` jest od tego dnia włączony.
