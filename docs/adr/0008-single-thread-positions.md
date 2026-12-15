# ADR 0008: Pozycje dopasowań jednym wątkiem dla wyrażeń jednoznacznych

Status: przyjęty (2026-12-15, właściciel: „tak”) i zaimplementowany; punkt 2 planu v0.2.0.

## Kontekst

`FindAll` przegrywał na gęstych krótkich dopasowaniach (`docs/bench/2026-12-15-0cb6e9e.tsv`): słowa 2,2 raza
wolniej niż `coregex` i 1,24 raza niż `regexp`, daty z grupami 1,6 raza wolniej niż `go-re2`. Tor z pozycjami
(`internal/exec/slim.go`) prowadzi na każdym znaku dwie listy wątków i kopiuje pozycje grup, choć w takich
wyrażeniach żyje zawsze najwyżej jeden wątek.

## Decyzja

1. Program jest **jednoznaczny**, gdy po każdym znaku (i na starcie) najwyżej jedna instrukcja znaku przyjmuje
   następny znak. Dla takiego programu budujemy tablicę stan × klasa znaku (`internal/prog/single.go`):
   następny stan i miejsca, w których przed zużyciem znaku zapisać pozycję grupy.
2. Próba od jednej pozycji startu ma jeden wątek i jeden komplet pozycji (`internal/exec/single.go`). Starty
   idą po kolei, więc wygrywa najwcześniejszy. Pierwszeństwo: przejścia słabsze niż dopasowanie w tym samym
   stanie nie trafiają do tablicy, a przy mocniejszych pamiętamy ostatnie dopasowanie i czytamy dalej.
3. Nieudane próby mogą czytać te same znaki wiele razy (`[a-z]+@` w długim ciągu liter). Gdy ich praca
   w jednym wywołaniu przekroczy 2 znaki na bajt już przejrzany plus 64, resztę napisu przejmuje tor z listami
   wątków. Czas jednego szukania zostaje liniowy.
4. Z tablicy nie korzystają programy z licznikami w stanie wątku, kotwicami, odwołaniami wstecznymi, pasujące
   do napisu pustego i takie, których tablica miałaby ponad 16 384 komórki (64 KB); zostają przy dawnym torze.
   Tak samo dopasowanie całego napisu (odmiana XSD).
5. Tablica powstaje przy pierwszym pytaniu o pozycje, raz na wyrażenie. Samo `MatchString` za nią nie płaci.
6. Krok to jeden przeczytany znak albo przeskoczony bajt. Liczba kroków `FindAllSteps` jest więc dla tych
   wyrażeń mniejsza niż w v0.1.0. Ograniczenie z SAFE-001 ma dla tego toru postać
   (długość napisu + 1) × (koszt programu + 3) + 64.

Dopasowania i pozycje grup się nie zmieniają.

## Pomiar

MacBook Air M4 na zasilaczu, `tools/bench -runs 5 -filter findall`, drzewo robocze na `ae70147`, 2026-12-15:

| Pomiar | v0.1.0 | teraz | `regexp` | `coregex` | `go-re2` | `regexp2` |
|---|---|---|---|---|---|---|
| słowa `[a-z0-9]+`, 4 KB | 93 µs | 21 µs | 74 µs | 39 µs | 115 µs | 125 µs |
| daty z trzema grupami, 1 MB | 6,6 ms | 1,4 ms | 23 ms | 1 013 ms | 4,2 ms | 17,5 ms |
| odstępy `\s+`, 4 KB | 39 µs | 16 µs | 71 µs | 34 µs | 95 µs | 107 µs |

Kolumna v0.1.0 to zapisany pomiar z 11:00, pozostałe są z jednego przebiegu. To pomiar roboczy; do README
trafi pełny pomiar przed v0.2.0.

## Skutki

- Wymaganie CORE-017; testy `TestSingleTable`, `TestSingleAgrees` (losowe programy, tablica wobec list wątków),
  `TestSingleLinear`, `TestSingleKeepsMatch`; `check`, czyli także `FuzzMatch`, porównuje oba tory.
- Skrót `TestResultDigest` jest nowy z powodu liczby kroków; bez niej jest taki sam jak w v0.1.0.
- Poza zakresem: `FindAll` dla wyrażeń niejednoznacznych i z kotwicami działa jak dotąd.
- Kod biblioteki się zmienia, więc v0.2.0 wymaga kampanii fuzzingu.
