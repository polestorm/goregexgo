# goregexgo — instrukcje dla Claude Code

Projekt: **własny silnik wyrażeń regularnych w czystym Go** dla rodziny go*go, niezależny od pakietu `regexp`
z biblioteki standardowej. Skrót roboczy: *regex.

Katalog i repozytorium założone 2026-12-14 w sesji goxpath3go z decyzji właściciela: „utwórz folder i repo
goregexgo, wpisz do niego założenia, zacznę w osobnej sesji realizować *regex”. Zdalne `origin` to prywatne
`github.com/polestorm/goregexgo`. Wcześniejsze decyzje właściciela (2026-12-14, `../goxpath3go/docs/adr/open-questions.md`
pkt 8, 12 i 13) są przepisane w `docs/brief.md`.

**Stan (2026-12-14):** jest tylko ten plik, `docs/brief.md` (założenia i plan startowy) i
`docs/adr/open-questions.md` (pytania do właściciela). Nie ma kodu, `go.mod`, licencji ani ADR. Pierwszy krok
nowej sesji: przeczytać `docs/brief.md`, zaproponować ADR 0001 (zakres i kryteria gotowości) i plan etapów,
i poczekać na przyjęcie przez właściciela.

## Jak pracujemy

- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane (układ katalogu,
  README, ROADIE, Go 1.26, podpisane tagi, czysty rodowód, fuzzing poza Makiem właściciela przez `fuzzboard`,
  dziennik testów, porównania z konkurencją);
- priorytety właściciela dla stosu XML: bezpieczeństwo, szybkość, niezależność (własny kod), walidowalność;
  rozmiar na końcu;
- najpierw test, potem kod; commit i push tylko na prośbę właściciela;
- **czysty rodowód**: piszemy z rekomendacji W3C, norm Unicode i publicznej literatury; **cudzych silników
  wyrażeń regularnych nie czytamy** (lista do ustalenia w `docs/provenance.md`, propozycja w `docs/brief.md`),
  wolno je uruchamiać jako czarną skrzynkę (wyrocznia);
- kod `../goxpath3go` (`internal/xregex`) i `../goxsdgo` (`internal/regex`) wolno czytać i przenosić świadomie
  (własny), z wierszem w `docs/provenance.md`; nie edytujemy ich stąd: prośby do ich sesji.

## Odstępstwa od reguł wspólnych

Brak (na razie).
