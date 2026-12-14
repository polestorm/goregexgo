# goregexgo — założenia i plan startowy

Spisane 2026-12-14 w sesji goxpath3go, żeby osobna sesja mogła zaplanować i zacząć projekt bez powtarzania
ustaleń. Co jest decyzją właściciela, jest tak oznaczone i cytowane; reszta to propozycje sesji goxpath3go do
przyjęcia albo zmiany w ADR 0001. Liczby mają datę i źródło; to, czego nie sprawdzono, jest oznaczone „do
sprawdzenia”.

## Po co

Rodzina go*go dopasowuje dziś wyrażenia regularne XSD i XPath pakietem `regexp` z Go, przez tłumaczenie
składni. To działa i jest liniowe, ale:

1. **nie ma odwołań wstecznych** (`(a)\1`), których wymaga XPath (F&O 3.1, 5.6.1.4); w goxpath3go wyrażenie
   z odwołaniem daje błąd `xpath3-regex-back-reference` (23 przypadki QT3, stan z 2026-12-14, commit `c325490`);
2. **tryb wielowierszowy różni się od rekomendacji**: `^` i `$` nie powinny pasować po znaku nowego wiersza,
   który kończy napis (F&O 5.6.2); w RE2 nie da się tego zapisać (1 przypadek QT3);
3. **liczniki powyżej 1000** trzeba rozwijać na kopie, a bardzo duże (`a{2147483647}`) kończą się błędem limitu
   (2 przypadki QT3);
4. **wynik zależy od wersji Go**: tablice Unicode i szczegóły `regexp` zmieniają się z wydaniami Go; rodzina nie
   ma nad tym kontroli (determinizm, litera D w ROADIE);
5. **niezależność**: priorytet właściciela to własny kod w torze przetwarzania danych.

## Decyzje właściciela (2026-12-14)

- Pytanie o wspólną bibliotekę: „należy […] zastanowić się, czy nie jest to biblioteka, która mogłaby być
  agnostyczna do pozostałych (goregexgo)” oraz „Czy jesteśmy w stanie napisać uniwersalną i wydajną bibliotekę
  regex spełniającą nasze kryteria?”.
- Kierunek: „Możemy dla uproszczenia początkowego rozwoju zastosować wbudowane w Go wersje i jednocześnie
  rozwijać własne *unicode i *regex (na razie jako opt-in, później jako opt-out); i dać możliwość podczas
  kompilacji zdecydowania, czy konsumentowi zależy na determinizmie, czy zmniejszeniu zależności od innych
  bibliotek”.
- „utwórz folder i repo goregexgo, wpisz do niego założenia, zacznę w osobnej sesji realizować *regex”.

Wniosek z tych decyzji: goregexgo to osobne repozytorium rodziny; konsumenci (najpierw goxpath3go) włączają je
znacznikiem kompilacji obok wariantu na `regexp`, dziś jako opcję, później jako domyślne.

## Odbiorcy

Stan z 2026-12-14 (przeszukane katalogi `go*go`, pliki poza testami i `tools/`):

| Projekt | Co ma dziś | Czego potrzebuje od goregexgo |
|---|---|---|
| goxpath3go | `internal/xregex`: parser składni XPath, klasy jako zbiory przedziałów, tłumaczenie na RE2 | odmiana XPath 3.1 z flagami `s`, `m`, `i`, `x`, `q`; szukanie fragmentu; kolejne nienakładające się dopasowania z pozycjami grup; liczba grup i grupa nadrzędna każdej grupy; odpowiedź, czy wyrażenie pasuje do napisu pustego |
| goxsdgo | `internal/regex`: to samo dla XSD 1.0, dopasowanie całego napisu | odmiana XSD (1.0, w przyszłości 1.1), dopasowanie całego napisu, `\i` i `\c` według wybranego wydania XML |
| goxslt3go (planowany) | nic | to samo co goxpath3go, plus `xsl:analyze-string` |
| gomermaidgo, gopdfgo, gosettingsgo, goauthgo, gopeekgo, goxmlgo | `regexp` z Go do własnych, stałych wzorców w składni RE2 | nic pilnego; odmiana zgodna z RE2 pozwoliłaby im kiedyś zrezygnować z `regexp` (do decyzji, pytanie 2) |

Interfejs, którego dziś używa goxpath3go (`internal/xregex`, commit `c325490`), to dobry punkt wyjścia dla API:

    Compile(pattern string, flags Flags) (*Regexp, *Error)   // kody: syntax, too-large, back-reference
    (*Regexp).MatchString(s string) bool
    (*Regexp).FindAll(s string) [][]int      // pary indeksów bajtów: całość i grupy; −1, gdy grupa nie brała udziału
    (*Regexp).Groups() int
    (*Regexp).Parent(n int) int              // grupa nadrzędna grupy n (dla fn:analyze-string)
    (*Regexp).MatchesEmpty() bool

## Zakres (propozycja do ADR 0001)

- **Rdzeń niezależny od odmiany**: drzewo wyrażenia (znak ze zbioru przedziałów, konkatenacja, alternatywa,
  licznik zachłanny i leniwy, grupa przechwytująca, kotwice, odwołanie wsteczne), kompilacja do programu,
  dopasowanie. Znaczenie klas znaków jest ustalone przed rdzeniem: do rdzenia trafiają gotowe zbiory przedziałów.
- **Odmiany jako osobne parsery** na tym samym rdzeniu: XSD 1.0 i 1.1 (XML Schema Part 2, dodatek F; XSD 1.1
  Part 2, dodatek G), XPath 3.1 (F&O 5.6.1 i 5.6.2). Odmiana zgodna z RE2 albo Perlem: do decyzji (pytanie 2).
- **Semantyka dopasowania jak w Perlu** (pierwsza alternatywa wygrywa, liczniki zachłanne albo leniwe), bo tego
  wymaga F&O 5.6.4–5.6.6; dopasowanie całego napisu dla XSD.
- **Odwołania wsteczne** i poprawne kotwice wielowierszowe: to powód istnienia projektu.
- **Unicode**: kategorie, bloki, zwijanie wielkości liter. Na start z pakietu `unicode` z Go za warstwą
  wewnętrzną, docelowo z `gounicodego` (osobne repozytorium, jeszcze nie założone; pytanie 3).
- **Poza zakresem na start** (propozycja): spojrzenia w przód i w tył, grupy nazwane, klasy POSIX, tryb bajtowy,
  zamiana i dzielenie napisów (to robią odbiorcy na pozycjach dopasowań).

## Bezpieczeństwo: gwarancja czasu

Pierwszy priorytet. Dzisiejszy wariant na RE2 jest liniowy względem długości napisu; własny silnik nie może być
gorszy tam, gdzie RE2 działa.

- Wyrażenia **bez odwołań wstecznych**: algorytm bez nawrotów (symulacja automatu niedeterministycznego albo
  równoważny), czas O(długość napisu × rozmiar programu), pamięć ograniczona rozmiarem programu.
- Wyrażenia **z odwołaniami wstecznymi**: problem jest NP-trudny w ogólności, więc gwarancji liniowej nie ma.
  Potrzebny jawny kontrakt: budżet kroków podawany przez wywołującego (goxpath3go ma `EvalOptions.MaxSteps`)
  i błąd z kodem po jego wyczerpaniu, nigdy zawieszenie. Projekt silnika dla tej klasy to główna decyzja
  techniczna ADR 0001.
- **Limity jako część kontraktu**, z kodami błędów: rozmiar programu po rozwinięciu liczników, zagnieżdżenie
  grup, długość wzorca. Dzisiejsze wartości w `internal/xregex` (licznik 1000 na kopię, 1 MiB tekstu, ok. miliona
  instrukcji) wynikają z ograniczeń `regexp/syntax` i z jednego znaleziska fuzzera w goxsdgo (KI-15: liczniki
  zagnieżdżone dawały ponad 10 GB pamięci przy kompilacji); własny silnik powinien mieć liczniki bez kopiowania
  i własne, zmierzone limity.
- Fuzzery od pierwszego etapu: parser każdej odmiany, kompilacja, dopasowanie; porównanie różnicowe z `regexp`
  na wyrażeniach, które oba silniki rozumieją.

## Wyrocznie i korpusy testów

- **QT3** (`w3c/qt3tests`, commit `201a6e4`, przypięty w `../goxpath3go/testdata/qt3/manifest.tsv`): zestawy
  `fn/matches.xml`, `fn/matches.re.xml`, `fn/replace.xml`, `fn/tokenize.xml`, `fn/analyze-string.xml`, razem
  1 343 przypadki uruchamiane przez goxpath3go, z czego 1 317 przechodzi na wariancie RE2 (2026-12-14, commit
  `c325490`). Cel: wszystkie, także 26 dziś nieprzechodzących. `fn/matches.re.xml` to 1 012 przypadków (wzorce
  z oczekiwanymi wynikami), dobry korpus samego silnika (do sprawdzenia, jak je wyłuskać bez silnika XPath).
- **Zestaw W3C XML Schema** (grupa MS-Regex i inne), którego używa goxsdgo: korpus odmiany XSD.
- **`regexp` z Go jako czarna skrzynka**: test różnicowy na wspólnym podzbiorze składni.
- Pomiar szybkości i pamięci względem `regexp` z Go i innych silników w Go (lista kandydatów do ustalenia przy
  porównaniu; np. `dlclark/regexp2`, do potwierdzenia): według reguł wspólnych o porównaniach, z publicznym wsadem
  i metodologią. Uczciwie: `regexp` z Go jest dojrzały i szybki; README ma powiedzieć, gdzie jesteśmy wolniejsi.

## Czysty rodowód (propozycja listy do `docs/provenance.md`)

Źródła: XML Schema Part 2 (1.0 Second Edition, dodatek F; 1.1, dodatek G), F&O 3.1 rozdz. 5.6, UTS #18 (Unicode
Regular Expressions), pliki Unicode Character Database, publikacje naukowe i artykuły o automatach (do ustalenia
z właścicielem, czy artykuły opisujące konkretne implementacje, np. serię o RE2, traktujemy jako literaturę).
Nie czytamy kodu: RE2 i pakietu `regexp` z Go (używamy go tylko jako wyroczni; reguła rodziny: „biblioteka
standardowa Go jest źródłem publicznym, którego używamy jako zależności; jej kodu nie przepisujemy”), PCRE, Oniguruma,
silników Javy, .NET, Rusta, Pythona, `dlclark/regexp2`, silników wyrażeń w procesorach XPath i XSD (lista
w `../goxpath3go/docs/provenance.md`).

Kod własny, który wolno przenieść z wierszem w tabeli rodowodu:

- `../goxpath3go/internal/xregex/` (commit `c325490`): parser odmiany XPath, flagi, zbiory przedziałów, warianty
  wielkości liter, tablica bloków Unicode z generatorem, testy;
- `../goxsdgo/internal/regex/` (commit `a0a1d09`): parser odmiany XSD 1.0, `\i` i `\c` według XML 1.0 Second
  i Fifth Edition, ADR 0005 i 0012 tamże.

## Integracja z odbiorcami

- goxpath3go: `internal/xregex` dostaje drugi plik implementacji ze znacznikiem kompilacji (nazwa do ustalenia,
  np. `goregexgo`); bez znacznika zostaje `regexp`. `go.mod` goxpath3go wymieni wtedy goregexgo (odstępstwo od
  „jedyna zależność: goxmlgo”, do zapisania w jego ADR). Zmiany w goxpath3go robi sesja goxpath3go.
- Kolejność „opt-in, później opt-out” (decyzja właściciela): domyślny wariant zmienia się dopiero, gdy goregexgo
  przejdzie korpusy i pomiary co najmniej tak dobrze jak wariant RE2.
- goxsdgo: tak samo, osobną decyzją jego sesji.

## Plan etapów (propozycja)

| Etap | Zakres |
|---|---|
| 0 | Szkielet rodziny: ADR 0001 (zakres, kontrakt czasu, kryteria gotowości), `docs/provenance.md`, `requirements/`, `LICENSE`, `NOTICE`, `go.mod` (`github.com/polestorm/goregexgo`, Go 1.26), CI |
| 1 | Rdzeń bez odwołań wstecznych: drzewo, kompilacja, dopasowanie bez nawrotów, grupy, liczniki bez kopiowania, kotwice (w tym wielowierszowe według F&O); limity i kody błędów; fuzzery; test różnicowy z `regexp` |
| 2 | Odmiany XPath 3.1 i XSD (przeniesione parsery), Unicode za warstwą wewnętrzną; QT3 i zestaw XSD jako korpusy |
| 3 | Odwołania wsteczne z budżetem kroków; flaga `i` dla odwołań (F&O 5.6.2) |
| 4 | Podłączenie w goxpath3go jako opcja (prośba do jego sesji), przebieg QT3 na obu wariantach |
| 5 | Porównanie z konkurencją, kampania fuzzingu, v0.1.0 |

## Kryteria gotowości (szkic do ADR 0001)

Każde z literą ROADIE przy przyjmowaniu ADR: wszystkie przypadki QT3 z pięciu zestawów wyżej; brak regresji
względem wariantu RE2 w goxpath3go i goxsdgo; czas liniowy dla wyrażeń bez odwołań wstecznych pokazany testem
na wzorcach złośliwych; budżet kroków dla wyrażeń z odwołaniami; fuzzing wydania; pomiar względem `regexp`
z metodologią.
