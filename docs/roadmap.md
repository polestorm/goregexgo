# Plan

Zakres i kryteria zakończenia: [ADR 0001](adr/0001-scope-and-acceptance.md). Szacunków czasu jeszcze nie ma;
dopisujemy je z datą, gdy etap 1 pokaże tempo.

| Etap | Zakres | Wynik | Stan |
|---|---|---|---|
| 0 | Szkielet rodziny: `LICENSE`, `NOTICE`, `go.mod`, README (szkic), `docs/`, `requirements/` z testem pokrycia, CI | testy projektu przechodzą | wykonany 2026-12-14; CI nie było jeszcze uruchomione (brak wypchnięcia) |
| 1 | Rdzeń bez odwołań: drzewo, kompilacja, dopasowanie bez nawrotów, grupy, liczniki (ADR 0002), kotwice, limity i kody | fuzzery kompilacji i dopasowania; test różnicowy z `regexp`; test czasu na wzorcach złośliwych | kod i testy gotowe 2026-12-14 (`internal/charset`, `syntax`, `prog`, `exec`); ADR 0002 przyjęty 2026-12-14; do zamknięcia etapu: ADR z wartościami limitów po pomiarze (pytanie 9), kampania `FuzzMatch` na stacji |
| 2 | Odmiany XPath 3.1 i XSD 1.0 (parsery przeniesione, dają drzewo), `internal/unitab` | `fn/matches.re.xml` wyłuskany narzędziem z `tools/`; testy przeniesione z obu projektów; fuzzery parserów | — |
| 3 | Odwołania wsteczne z budżetem kroków, flaga `i` dla odwołań | 23 przypadki QT3 z odwołaniami na poziomie silnika | — |
| 4 | Podłączenie w goxpath3go jako opcja (prośba do jego sesji), potem goxsdgo | pięć zestawów QT3 i zestaw W3C XML Schema na obu wariantach | — |
| 5 | Porównanie z konkurencją, kampania fuzzingu, v0.1.0 (tag podpisany) | README z tabelą, `docs/methodology.md`, dziennik testów | — |

## Kolejność i bramki

- etap 1 zaczyna się od przeglądu szkiców `requirements/core.md` i `requirements/safety.md` oraz od prototypu
  liczników; ADR 0002 (liczniki) i ADR z wartościami limitów powstają w tym etapie;
- etap 2 przypina wersje specyfikacji w `provenance.md` i pobiera QT3 manifestem z przypiętym commitem;
- przed etapem 5: lista kandydatów do porównania i publiczny wsad (pytanie 6 w `adr/open-questions.md`);
- XSD 1.1 i odmiana zgodna z RE2 albo Perlem: po v0.1.0, osobnymi decyzjami.
