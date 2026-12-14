# 0001 Zakres i kryteria gotowości

Status: przyjęta · 2026-12-14 (właściciel: „przyjmuję ADR 0001, zacznij etap 0”)

Punkty oznaczone „pytanie N” rozstrzygają pytania z `open-questions.md` tak, jak tu zapisano; co zostaje otwarte,
mówi tamten plik.

## Kontekst

Rodzina go*go dopasowuje wyrażenia regularne XSD i XPath pakietem `regexp` z Go, przez tłumaczenie składni
(`goxpath3go/internal/xregex`, commit `c325490`; `goxsdgo/internal/regex`, commit `a0a1d09`). Powody własnego
silnika podaje `../brief.md`: brak odwołań wstecznych (23 przypadki QT3), kotwice wielowierszowe niezgodne
z F&O 5.6.2 (1 przypadek), liczniki powyżej 1000 (2 przypadki), wynik zależny od wersji Go, niezależność.
Decyzje właściciela z 2026-12-14: osobne repozytorium, u odbiorców najpierw opcja (znacznik kompilacji),
później wariant domyślny.

Priorytety właściciela: bezpieczeństwo, szybkość, niezależność, walidowalność; rozmiar na końcu.

## Decyzja

1. **Moduł `github.com/polestorm/goregexgo`**, Go 1.26, bez zależności poza biblioteką standardową. W kodzie
   biblioteki nie ma importu `regexp` ani `regexp/syntax` (sprawdza to test); `regexp` występuje tylko w testach
   jako wyrocznia.
2. **Jeden pakiet publiczny `regex`** (pytanie 7) i pakiety wewnętrzne: `internal/syntax` (drzewo wyrażenia
   i parsery odmian), `internal/charset` (zbiory przedziałów, przeniesione), `internal/unitab` (kategorie, bloki,
   zwijanie wielkości liter), `internal/prog` (program i kompilacja), `internal/exec` (dopasowanie).
3. **Odmiany w v0.1.0: XPath 3.1** (F&O 5.6.1 i 5.6.2, flagi `s`, `m`, `i`, `x`, `q`) **i XSD 1.0** (Part 2,
   dodatek F, `\i` i `\c` według XML 1.0 Second albo Fifth Edition). XSD 1.1 (dodatek G) zaraz po v0.1.0, o ile
   różnice nie okażą się drobne. Odmiana RE2 albo Perla: **nie w v0.1.0** (pytanie 2); rdzeń nie może jej
   wykluczać, dlatego drzewo wyrażenia nie zna pojęć XSD ani XPath.
4. **Semantyka jak w Perlu**: pierwsza alternatywa wygrywa, liczniki zachłanne i leniwe; dla XSD dopasowanie
   całego napisu. Kotwice wielowierszowe dokładnie według F&O 5.6.2.
5. **Dwa tory wykonania jednego programu** (pytanie 1):
   - wyrażenie **bez odwołań wstecznych**: symulacja automatu niedeterministycznego z wątkami w kolejności
     priorytetu, bez nawrotów. Gwarancja: czas O(długość napisu × rozmiar programu), pamięć O(rozmiar programu
     × liczba grup), niezależnie od wzorca;
   - wyrażenie **z odwołaniami wstecznymi**: nawracanie z budżetem kroków. Bez gwarancji liniowej (problem jest
     NP-trudny); gwarancją jest budżet. Tor wybiera kompilacja, wywołujący może go odczytać.
6. **Budżet kroków** podaje wywołujący; obowiązuje oba tory (w torze liniowym jest tylko dodatkowym
   bezpiecznikiem). Zero oznacza wartość domyślną, wartość ujemna brak budżetu (jak limity w `goxmlgo`
   i `gozipgo`). Wyczerpanie daje błąd ze stałym kodem, nigdy zawieszenie ani wynik „nie pasuje”.
7. **Limity jako część kontraktu**, ze stałymi kodami: długość wzorca, zagnieżdżenie grup, rozmiar programu.
   Wartości domyślne mierzymy w etapie 1 i zapisujemy w osobnym ADR; nie przepisujemy wartości z `internal/xregex`,
   bo wynikały z ograniczeń `regexp/syntax`.
8. **Liczniki**: `a{2147483647}` i liczniki zagnieżdżone nie mogą kosztować pamięci proporcjonalnej do licznika
   (znalezisko KI-15 w goxsdgo). Sposób (instrukcja licznika, zbiory liczników na wątek, odrzucanie przez
   najmniejszą możliwą długość dopasowania, ograniczone kopiowanie małych liczników) to **główne ryzyko etapu 1**:
   rozstrzyga je ADR 0002 po prototypie i pomiarze. Warunek: gwarancja z punktu 5 zostaje.
9. **API** (pytanie 4), na wzór dzisiejszego `internal/xregex`: wejście `string`, pozycje w bajtach, pary
   indeksów dla całości i grup (−1, gdy grupa nie brała udziału). Kompilacja osobna dla każdej odmiany; dopasowanie
   gdziekolwiek, całego napisu, kolejne nienakładające się dopasowania; liczba grup, grupa nadrzędna grupy,
   odpowiedź „pasuje do napisu pustego”. Zamiana i dzielenie napisów zostają u odbiorców. `[]byte` i strumień:
   poza v0.1.0.
10. **Unicode** (pytanie 3): na start pakiet `unicode` z Go, wyłącznie przez `internal/unitab`, plus własna
    tablica bloków z generatorem (przeniesiona). Wynik zależy wtedy od wersji Go; README mówi to wprost, a test
    zapisuje wersję Unicode, na której przeszedł. Przejście na `gounicodego` to zmiana jednego pakietu.
11. **Poza zakresem v0.1.0**: spojrzenia w przód i w tył, grupy nazwane, klasy POSIX, tryb bajtowy, zamiana
    i dzielenie, automat deterministyczny i filtry literałów (przyspieszenia po v0.1.0, gdy pomiar pokaże, gdzie).
12. **Błędy**: typ `Error` ze stałym kodem i pozycją we wzorcu; katalog w `../errors.md`; kod raz wydany nie
    zmienia znaczenia.
13. **Rodowód** (pytanie 5): źródła to rekomendacje W3C, UTS #18, pliki UCD i literatura o automatach. Kodu
    silników z listy w `../brief.md` nie czytamy. Rekomendacja: publikacje naukowe tak; artykuły, które zawierają
    kod konkretnej implementacji (np. seria o RE2), **nie**, dopóki właściciel nie zdecyduje inaczej. Przeniesiony
    kod własny dostaje wiersze w `../provenance.md`.
14. **Porównanie z konkurencją** (pytanie 6): `regexp` z Go na pewno; pozostali kandydaci i publiczny wsad do
    ustalenia przed etapem 5, według reguł wspólnych. Do tego czasu README nie ma tabeli z liczbami.

## Etapy

| Etap | Zakres | Wynik |
|---|---|---|
| 0 | Szkielet rodziny: `LICENSE`, `NOTICE`, `go.mod`, README (szkic), `docs/` (provenance, roadmap, testing, test-log, errors, CHANGELOG), `requirements/` z testem pokrycia, CI | puste testy przechodzą w CI |
| 1 | Rdzeń bez odwołań: drzewo, kompilacja, dopasowanie bez nawrotów, grupy, liczniki (ADR 0002), kotwice, limity i kody; drzewo budowane w testach ręcznie i z małego parsera testowego | fuzzery kompilacji i dopasowania; test różnicowy z `regexp`; test czasu na wzorcach złośliwych |
| 2 | Odmiany XPath 3.1 i XSD 1.0 (parsery przeniesione, zamiast napisu RE2 dają drzewo), `internal/unitab` | `fn/matches.re.xml` wyłuskany narzędziem z `tools/` (niżej); testy przeniesione z obu projektów; fuzzery parserów |
| 3 | Odwołania wsteczne z budżetem kroków, flaga `i` dla odwołań | 23 przypadki QT3 z odwołaniami na poziomie silnika |
| 4 | Podłączenie w goxpath3go jako opcja (prośba do jego sesji), potem goxsdgo | pięć zestawów QT3 i zestaw W3C XML Schema na obu wariantach |
| 5 | Porównanie z konkurencją, kampania fuzzingu, v0.1.0 (tag podpisany) | README z tabelą, `docs/methodology.md`, dziennik testów |

**Korpus `fn/matches.re.xml` bez silnika XPath** (sprawdzone 2026-12-14 na `w3c/qt3tests` `201a6e4`): 1 012
przypadków, z czego 699 ma stały kształt `(every $s in tokenize('…', ',') satisfies matches($s, '^(?:W)$')) and
(… not(matches(…)))`, 312 to wywołania `matches(…)`, 1 zaczyna się od `not`; 266 oczekuje błędu. Wystarczy
narzędzie, które rozpoznaje te kształty i literały napisowe XPath, i które kończy się błędem, gdy któregoś
przypadku nie rozpozna. Pliki QT3 pobieramy manifestem z przypiętym commitem i sumą, nie kopiujemy z goxpath3go.

## Kryteria gotowości v0.1.0

Wszystkie jednocześnie, zmierzone i zapisane z datą i commitem w `../testing.md`:

| # | Kryterium | ROADIE |
|---|---|---|
| 1 | `fn/matches.re.xml`: 1 002 z 1 002 na poziomie silnika (poprawka z 2026-12-14, zgoda właściciela: wcześniej „1 012 z 1 012”; plik ma 1 009 przypadków, z czego 1 002 dotyczą XPath 3.1 z XSD 1.1, pytanie 12) | R, O |
| 2 | Pięć zestawów QT3 w goxpath3go z wariantem goregexgo: 1 343 z 1 343 (dziś 1 317 na RE2) | R, I |
| 3 | Brak regresji względem wariantu RE2: goxpath3go (QT3) i goxsdgo (zestaw W3C XML Schema) | R |
| 4 | Czas liniowy bez odwołań wstecznych: test na wzorcach złośliwych, czas rośnie liniowo z długością napisu | E |
| 5 | Wyrażenia z odwołaniami: wyczerpanie budżetu daje błąd z kodem; test na wzorcach wykładniczych | D, E |
| 6 | Test różnicowy z `regexp` na wspólnym podzbiorze składni: zero różnic poza spisanymi w `../differences.md` | R, O |
| 7 | Fuzzing wydania: parser każdej odmiany, kompilacja, dopasowanie; czas w godzinach rdzenia do ustalenia przy etapie 5, zero otwartych znalezisk | R |
| 8 | Brak importu `regexp` i zależności zewnętrznych w kodzie biblioteki (test) | I |
| 9 | Ten sam wynik w obrębie wersji biblioteki i wersji Unicode; wersja Unicode zapisana przy pomiarze | D |
| 10 | Pomiar czasu i pamięci względem `regexp` z metodologią i surowym wynikiem; README mówi, gdzie jesteśmy wolniejsi | O, E |
| 11 | Każde wymaganie z `requirements/` ma test (test pokrycia wymagań) | R, A |

## Skutki

- Dwa tory to dwa wykonawcy do przetestowania i fuzzowania; w zamian gwarancja liniowa dla zwykłych wyrażeń
  nie zależy od budżetu.
- Bez automatu deterministycznego i filtrów literałów v0.1.0 będzie na części wzorców wolniejsza od `regexp`
  z Go. To jest przyjęte: najpierw poprawność i gwarancja czasu, przyspieszenia po pomiarze.
- Do czasu `gounicodego` powód „wynik zależny od wersji Go” jest usunięty tylko w części (silnik tak, tablice
  Unicode nie).
- goxpath3go i goxsdgo dostaną zależność od goregexgo w `go.mod` (ich własne ADR, ich sesje).
