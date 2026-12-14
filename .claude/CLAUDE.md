# goregexgo — instrukcje dla Claude Code

Projekt: **własny silnik wyrażeń regularnych w czystym Go** dla rodziny go*go, niezależny od pakietu `regexp`
z biblioteki standardowej. Skrót roboczy: *regex.

Katalog i repozytorium założone 2026-12-14 w sesji goxpath3go z decyzji właściciela: „utwórz folder i repo
goregexgo, wpisz do niego założenia, zacznę w osobnej sesji realizować *regex”. Zdalne `origin` to prywatne
`github.com/polestorm/goregexgo`. Wcześniejsze decyzje właściciela (2026-12-14, `../goxpath3go/docs/adr/open-questions.md`
pkt 8, 12 i 13) są przepisane w `docs/brief.md`.

**Stan (2026-12-14):** ADR 0001 przyjęty, etap 0 zacommitowany (`df45f2f`). **Etap 1 (rdzeń bez odwołań
wstecznych): kod i testy gotowe, niezacommitowane**: `internal/charset` (zbiory znaków), `internal/syntax`
(drzewo), `internal/prog` (kompilator, limity), `internal/exec` (tor bez nawrotów, `FindAll`, test różnicowy
z `regexp`, test czasu liczący kroki, `FuzzMatch`). Publicznego API i parserów odmian nie ma. Do zamknięcia
etapu 1: wartości limitów po pomiarze (pytanie 9), kampania `FuzzMatch` przez `fuzzboard`. ADR 0002 (liczniki,
kontrakt czasu) przyjęty 2026-12-14. CI na GitHubie nie startuje z powodu rozliczeń konta
(pytanie 11). **Następny krok: etap 2** (parsery XPath 3.1 i XSD 1.0 dające drzewo, `internal/unitab`, korpus
`fn/matches.re.xml`).

Zacznij od `docs/adr/0001-scope-and-acceptance.md` i `docs/adr/0002-counters.md`, potem `docs/roadmap.md`, `docs/provenance.md`,
`docs/adr/open-questions.md`; `docs/brief.md` to założenia sprzed ADR 0001.

## Kryteria gotowości v0.1.0 (skrót ADR 0001)

| # | Kryterium | ROADIE |
|---|---|---|
| 1 | `fn/matches.re.xml`: 1 012 z 1 012 na poziomie silnika | R, O |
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

Brak (na razie).
