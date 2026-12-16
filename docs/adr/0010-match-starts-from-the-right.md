# ADR 0010: Początki dopasowań z przebiegu wstecz dla `FindAll` w wyrażeniach niejednoznacznych

Status: przyjęty (2026-12-16, właściciel: „zgadzam się”, z limitem 1 MiB) i zaimplementowany (drzewo robocze);
pierwszy punkt planu v0.3.0.

## Kontekst

Po v0.2.0 jedyny pomiar `findall`, w którym jesteśmy wolniejsi od `regexp`, to `([a-z]+)e ` (słowa kończące
się na „e”): 130 µs wobec 94 µs `regexp`, 47 µs `coregex` i 45 µs `go-re2` (`docs/bench/2026-12-15-95b75b2.tsv`).
Wyrażenie jest niejednoznaczne: na literze „e” żyją dwa wątki (pętla `[a-z]+` i `e`), więc tablica jednego
wątku z ADR 0008 go nie obejmuje i całość idzie torem z listami wątków (`internal/exec/slim.go`).

Profil (2026-12-16, `cd49a27`, M4, tekst 4 KB ze słów): 86% czasu to `runSlim` i `addSlim`. Tor prowadzi listy
wątków przez **każdą** literę tekstu i na każdej pozycji dokłada wątek startowy, choć dopasowanie zaczyna się
tylko na początku słowa kończącego się na „e”. Przeskok do początku dopasowania (`prog.First`) nic tu nie daje,
bo początkiem może być każda litera.

## Prototyp (2026-12-16)

Kopia `cd49a27` poza repozytorium, ta sama maszyna. Do toru z listami doszedł tryb „start tylko w `from`”
(bez przeskoku i bez dokładania startów), a pozycje, od których zaczyna się jakieś dopasowanie, policzono
z góry, poza pomiarem. `FindAll` szedł od znanego początku do znanego początku. Wynik zgodny z dzisiejszym
`FindAll` dla trzech wyrażeń. Mediana z 3 przebiegów `go test -bench`:

| Wyrażenie, tekst 4 KB | dziś | prototyp (bez przebiegu wstecz) |
|---|---|---|
| `([a-z]+)e ` (175 dopasowań) | 155 µs | 36 µs |
| `(\w+)\s(\w+)` (400 dopasowań, tablica jednego wątku) | 22 µs | 31 µs |

Automat z tablicą przejść czyta ten tekst w około 8,5 µs (`MatchString` dla `[a-z]+e[0-9]`, bez dopasowania).
Przebieg wstecz kosztowałby podobnie, więc szacunek dla `([a-z]+)e ` to około 45 µs zamiast 155 µs na M4, czyli
około 3,4 raza szybciej. To poziom `coregex` i `go-re2`. Drugi wiersz pokazuje, że wyrażeniom z tablicą jednego
wątku nowa droga szkodzi, więc ich nie obejmuje.

## Decyzja

1. **Przebieg wstecz.** Z drzewa wyrażenia budujemy program **odwrócony**: konkatenacje w odwrotnej kolejności,
   kotwice `^` i `$` zamienione miejscami, bez grup. Automat z tablicą przejść (`internal/exec/dfa.go`) dla
   tego programu, bez kotwiczenia na początku, czyta napis **od końca do początku**. Każda pozycja, na której
   jest w stanie akceptującym, to pozycja, od której zaczyna się jakieś dopasowanie. Zapisujemy je w mapie
   bitowej (jeden bit na bajt).
2. **Pozycje do przodu.** `FindAll` szuka w mapie najbliższego początku nie mniejszego niż bieżąca pozycja
   i od niego uruchamia tor z listami wątków w trybie „start tylko tutaj”. Ten tor daje dopasowanie
   z pierwszeństwem gałęzi (leftmost-first) i pozycje grup, jak dziś. Najwcześniejszy początek dopasowania to
   najmniejsza zaznaczona pozycja, więc wynik się nie zmienia. Reguły dopasowania pustego z `FindAll`
   zostają bez zmian.
3. **Kogo obejmuje.** Tylko `FindAll` (i `FindAllSteps`) w odmianie XPath, dla programu bez odwołań wstecznych,
   bez tablicy jednego wątku (ADR 0008) i bez liczników w stanie wątku, którego automat działa (zmieści się
   w limitach stanów). `MatchString`, `Search` i odmiana XSD bez zmian: przy pojedynczym szukaniu przebieg wstecz
   czytałby cały napis, nawet gdy dopasowanie jest na początku.
4. **Pamięć ograniczona stałą (SAFE-002).** Mapa bitowa ma najwyżej 128 KiB, więc nowa droga działa dla
   napisów do 1 MiB. Dłuższe napisy idą dzisiejszym torem. Alternatywa do decyzji: pamiętać stan automatu co
   64 KiB i odtwarzać mapę kawałkami (dwa przebiegi wstecz, pamięć n/64 KiB stanów). Rekomendacja: zacząć od
   limitu 1 MiB, bo jest prostszy, a wrócić do kawałków, gdy pomiar na dużym tekście pokaże potrzebę.
5. **Kroki.** Przebieg wstecz liczy krok za każdy przeczytany znak. Część do przodu liczy jak dziś. Ograniczenie
   z SAFE-001 dla jednego szukania zmienia się więc o długość napisu i trzeba je dopisać w wymaganiu. Liczba
   kroków `FindAllSteps` dla objętych wyrażeń się zmieni, więc zmieni się też pełny skrót `TestResultDigest`.
   Skrót bez kroków ma zostać ten sam.
6. **Wybór drogi przy wyrażeniu.** Program odwrócony i jego automat powstają leniwie, przy pierwszym `FindAll`,
   raz na wyrażenie, tak jak tablica z ADR 0008. `MatchString` za nie nie płaci. Gdy automat odwrócony przekroczy
   limit stanów w trakcie przebiegu, wywołanie kończy dzisiejszy tor. Wynik jest ten sam, a błąd budżetu
   pojawia się tylko tam, gdzie pojawiłby się dziś.

## Czego nie robimy

- **Automatu z pozycjami grup** (znaczniki na przejściach, Laurikari 2000; Trofimovich 2017). Dałby więcej, ale
  to osobny, duży silnik. Po tym ADR różnica do `coregex` i `go-re2` w tym pomiarze powinna zniknąć, więc nie
  ma powodu.
- **Szukania od literału w środku** (ADR 0007, część 2). Program odwrócony z punktu 1 jest jego pierwszą
  połową, więc ten ADR zmniejsza jego koszt, ale samego szukania od literału tu nie dodajemy.
- **Kwadratowego `FindAll` przy wyrażeniu, którego mocniejsza gałąź czyta dalej niż słabsza.** Przykład:
  `a.*b|a` na „aaa…” (2026-12-16, `cd49a27`): 1 000 znaków to 1,5 mln kroków, 4 000 znaków to 24 mln.
  Każde szukanie jest liniowe, ale każde czyta do końca napisu. Tak jest dziś i tak zostanie. Budżet
  `MaxSteps` obejmuje całe wywołanie i ogranicza ten przypadek. Poprawa to osobna decyzja, zapisuję ją jako
  pytanie w `docs/adr/open-questions.md`, jeśli właściciel zechce.

## Testy

- Test różnicowy: `FindAll` nową drogą i dzisiejszym torem na drzewach z generatora (`helpers_test.go`), w tym
  z kotwicami i trybem `m`. Wymuszenie każdej drogi przełącznikiem dostępnym tylko w testach.
- Test samej mapy: dla losowych drzew i napisów mapa zgadza się z próbą dopasowania zakotwiczonego od każdej
  pozycji (wzorzec z prototypu).
- `FuzzMatch` i `FuzzCompileMatch` porównują `FindAll` z wyrocznią. Sprawdzić, że nowa droga jest w nich
  osiągana, a jeśli nie, dodać ją do fuzzera.
- Kontrola ujemna: celowo zepsuty odwrócony `^`/`$` ma wywrócić test różnicowy.
- Przed v0.3.0: kampania fuzzingu (4 × 24 h rdzenia) i pełny pomiar `tools/bench`.

## Źródła

Języki regularne są zamknięte na odwrócenie: wyrażenie dla odwróconego języka powstaje przez odwrócenie
konkatenacji (Hopcroft, Motwani, Ullman, *Introduction to Automata Theory, Languages, and Computation*,
rozdz. 4.2). Automat bez kotwiczenia, który akceptuje na każdej pozycji, to ta sama konstrukcja podzbiorów co
w `dfa.go` (Rabin, Scott 1959; Thompson 1968), uruchomiona w drugą stronę. Cudzych silników nie czytamy.
Wiersz w `docs/provenance.md` dopiszę przy implementacji.

## Skutki

- `FindAll` dla wyrażeń niejednoznacznych staje się szacunkowo 3–4 razy szybszy na tekście, w którym
  dopasowania zaczynają się rzadziej niż co znak.
- Nowy kod: budowa programu odwróconego (`internal/prog`), czytanie wstecz w `dfa.go`, tryb „start tylko
  tutaj” w `slim.go` i `exec.go`, mapa w maszynie (do 128 KiB, zwalniana jak inne bufory powyżej 4 KB).
- Nowa ścieżka wymaga nowego fuzzingu przed wydaniem.

## Po implementacji (2026-12-16)

- Kotwice nie są zamieniane miejscami w drzewie, jak zakładał punkt 1. Lustro `^` i `$` nie jest dokładne:
  `^` w trybie `m` nie pasuje za #xA, które kończy napis, a `$` przed takim #xA pasuje. Program odwrócony
  zachowuje więc kotwice, a automat w trybie wstecz sprawdza je według ich definicji
  (`backHolds` w `internal/exec/dfa.go`). Kontrola ujemna: dwie celowo zepsute reguły wywracają
  `TestMarksAgree`.
- Mapa jest zaznaczana tylko na granicach znaków, bo `FindAll` tylko tam zaczyna.
- Przebieg wstecz, który przekroczy budżet kroków albo limit stanów, jest odrzucany razem ze swoimi krokami.
  Wywołanie idzie wtedy dawnym torem, więc wynik, kroki i błąd są takie jak bez mapy.
- Szukanie od zaznaczonej pozycji nie sprawdza napisów wymaganych (`prog.Required`), bo dopasowanie tam jest.
  Gdyby go nie było, to błąd w programie: `FindAll` kończy się wtedy paniką, a nie cichym złym wynikiem.
- Testy: `TestMarksAgree` (mapa wprost i `FindAll` z mapą i bez niej, 60 000 drzew, co trzecie z kotwicami
  na brzegach), `TestMarksLongInput`, `TestMarksSteps` (SAFE-001). W `FuzzMatch` druga maszyna szuka teraz
  dawnym torem bez mapy.
- Skrót `TestResultDigest` zmienił się na `56558d3c…`, bo zmieniły się kroki `FindAllSteps`. Skrót bez kroków
  jest taki sam jak na `cd49a27`.

Pomiar (2026-12-16, drzewo robocze na `cd49a27`, M4, ten sam tekst 4 KB co w prototypie, mediana z 3 przebiegów
`go test -bench`):

| Wyrażenie | `cd49a27` | z mapą |
|---|---|---|
| `([a-z]+)e ` | 150 µs | 34,6 µs |
| `[a-z]+ing` | 49,5 µs | 6,5 µs |
| `(\w+)\s(\w+)` (tablica jednego wątku, bez zmian) | 20,6 µs | 21,5 µs |
| `(a\|b)+c` | 5,2 µs | 4,9 µs |

Pełny pomiar `tools/bench` zostaje na kod kandydata v0.3.0.

## Zmiana po ADR 0011 (2026-12-16)

Automat dla programu odwróconego zastąpił automat wstecz po krawędziach zwykłego programu (ADR 0011). Daje on
tę samą mapę początków i dodatkowo zbiór wątków, które mogą jeszcze dojść do dopasowania. Program odwrócony
(`internal/prog/reverse.go`) nie wszedł do repozytorium. Testy tego ADR przechodzą na nowym automacie.
