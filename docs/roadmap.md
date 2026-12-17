# Plan

Zakres i kryteria zakończenia: [ADR 0001](adr/0001-scope-and-acceptance.md). Szacunków czasu jeszcze nie ma;
dopisujemy je z datą, gdy etap 1 pokaże tempo.

| Etap | Zakres | Wynik | Stan |
|---|---|---|---|
| 0 | Szkielet rodziny: `LICENSE`, `NOTICE`, `go.mod`, README (szkic), `docs/`, `requirements/` z testem pokrycia, CI | testy projektu przechodzą | wykonany 2026-12-14; CI nie było jeszcze uruchomione (brak wypchnięcia) |
| 1 | Rdzeń bez odwołań: drzewo, kompilacja, dopasowanie bez nawrotów, grupy, liczniki (ADR 0002), kotwice, limity i kody | fuzzery kompilacji i dopasowania; test różnicowy z `regexp`; test czasu na wzorcach złośliwych | wykonany 2026-12-14 (`f60c400`); kampania `FuzzMatch` na P16 zlecona 2026-12-14, wynik w `test-log.md` |
| 2 | Odmiany XPath 3.1 i XSD 1.0 (parsery przeniesione, dają drzewo), `internal/unitab`, publiczny pakiet `regex` | `fn/matches.re.xml` uruchamiany na samym silniku (czytnik kształtów w teście, bez osobnego narzędzia); testy przeniesione z obu projektów; fuzzery parsera i API | wykonany 2026-12-14: 984 z 1 002 przypadków QT3 (18 czeka na odwołania wsteczne), ADR 0003 (limity) przyjęty; kampania fuzzerów parsera i API zlecona po commicie |
| 3 | Odwołania wsteczne z budżetem kroków (ADR 0004), flaga `i` dla odwołań | 18 przypadków QT3 z listy znanych porażek przechodzi, lista jest pusta; zgodność torów i interpreter wzorcowy | wykonany 2026-12-14: 1 002 z 1 002 przypadków QT3; kampania `FuzzTracks`, `FuzzMatch`, `FuzzCompileMatch` zlecona po commicie |
| 4 | Podłączenie w goxpath3go jako opcja (prośba do jego sesji), potem goxsdgo | pięć zestawów QT3 i zestaw W3C XML Schema na obu wariantach | w toku od 2026-12-14. goxpath3go: wariant podłączony w drzewie roboczym (znacznik budowania `goregexgo`, bez commita), 1 343 z 1 343 na pięciu zestawach QT3, 26 przypadków więcej niż wariant na `regexp`, zero regresji. goxsdgo: pomiar w kopii poza repozytorium, zestaw W3C XSD 1.0 i schematy MF bez żadnej różnicy w werdyktach; podłączenie czeka na decyzję właściciela (publiczne repozytorium, prywatna zależność) |
| 5 | Wydajność (ADR 0005), porównanie z konkurencją, kampania fuzzingu, v0.1.0 (tag podpisany) | README z tabelą, `docs/methodology.md`, dziennik testów | w toku od 2026-12-14: automat z tablicą przejść, kopie liczników do 2 048 instrukcji, przeskok do początku dopasowania; `tools/bench` i pierwszy zapisany pomiar (szybciej niż `regexp` w 29 z 36 pomiarów). ADR 0005 przyjęty 2026-12-14; porównanie obejmuje też `grafana/regexp`, `coregex`, `go-re2`, `regexp2`. Znak wymagany i duże liczniki w pytaniu „czy pasuje” (ADR 0006, przyjęty 2026-12-15): zrobione 2026-12-14, pomiar powtórzony na `a4728be`. Fuzzing kandydata `a5f6397`: 4 × 24 h rdzenia bez znalezisk (2026-12-15). Szkice wymagań API-005 do API-008, DET-001 i DET-003 przyjęte z testami (2026-12-15). Zostaje: CI przy upublicznieniu (w tym pierwszy przebieg na Windows), tag |

## Kolejność i bramki

- etap 1 zaczyna się od przeglądu szkiców `requirements/core.md` i `requirements/safety.md` oraz od prototypu
  liczników; ADR 0002 (liczniki) i ADR z wartościami limitów powstają w tym etapie;
- etap 2 przypina wersje specyfikacji w `provenance.md` i pobiera QT3 manifestem z przypiętym commitem;
- przed etapem 5: lista kandydatów do porównania i publiczny wsad (pytanie 6 w `adr/open-questions.md`);
- XSD 1.1 i odmiana zgodna z RE2 albo Perlem: po v0.1.0, osobnymi decyzjami.

## Po v0.1.0

**v0.1.0 wydane 2026-12-15** (podpisany tag; kod biblioteki z `a5f6397`). Etap 5 zakończony.

Decyzja właściciela z 2026-12-15: „wydajemy v0.1.0 z obecnym kodem, poprawki w v0.2.0”. Kod v0.1.0 to kod
`a5f6397` (późniejsze commity zmieniają tylko testy i dokumenty). Do v0.2.0, każda zmiana z ADR, powtórzonym
pomiarem `tools/bench` i nowym fuzzingiem, w tej kolejności:

1. szukanie po literale ze środka wyrażenia, gdy wyrażenie zaczyna się klasą znaków albo `.*` (pomiar na
   `a4728be`: szukanie adresu 33 razy wolniej niż `coregex` i 2 razy wolniej niż `go-re2`, `.*` z literałem
   1,6 raza wolniej niż `coregex`); przy okazji znak wymagany dla liter bez rozróżniania wielkości (1,4 raza
   wolniej niż `go-re2`);
2. `FindAll` dla gęstych krótkich dopasowań (słowa: 1,2 raza wolniej niż `regexp`, 2,1 raza niż `coregex`;
   daty z grupami: 1,7 raza wolniej niż `go-re2`);
3. kompilacja wyrażenia używanego kilka razy (do 1,95 raza wolniej niż `regexp`, do 18,5 raza niż `regexp2`).

Stan 2026-12-15: punkt 1, ADR 0007: napisy wymagane (przyjęte) i numer stanu automatu jako początek wiersza
(przyjęte) zrobione. Punkt 2, ADR 0008 (przyjęty): pozycje jednym wątkiem dla wyrażeń jednoznacznych,
zrobione. Punkt 3, ADR 0009 (przyjęty): mniej przydziałów przy kompilacji, zrobione. Do v0.2.0
doszło uzupełnienie ADR 0008 o kotwice (przyjęte, zrobione). Pełny pomiar sześciu silników na
`95b75b2` zrobiony; fuzzing: trzy fuzzery po 24 h rdzenia bez znalezisk, `FuzzMatch` powtórzony na `2616f5e` (24 h, bez
znalezisk). **v0.2.0 wydane 2026-12-16.** Na v0.3.0:
`FindAll` dla wyrażeń niejednoznacznych (`([a-z]+)e `): ADR 0010 i ADR 0011 (przyjęte 2026-12-16), zrobione:
przebieg wstecz zaznacza początki dopasowań i odcina wątki bez szans, więc `FindAll` jest liniowy także dla
`a.*b|a`. Fuzzing kandydata `dd5ee30` (4 × 24 h rdzenia, bez znalezisk) i pełny pomiar `tools/bench` na nim
zrobione. **v0.3.0 wydane 2026-12-17.**

**Odłożone, do powrotu przy optymalizacji** (decyzja właściciela z 2026-12-15): szukanie od literału w środku
wyrażenia automatem odwróconym (ADR 0007, część 2). Pomiar: w najgorszym przypadku 1,9 raza wolniej niż
`coregex`, 1,65 raza niż `go-re2`; szacowany zysk kilkukrotny w szukaniu, gdy literał jest w tekście,
a dopasowania nie ma.

Bez zmian zostaje stały koszt wywołania (160 ns wobec 10 ns `coregex` dla `(a*)*b` bez `b` w napisie).

