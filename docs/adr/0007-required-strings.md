# ADR 0007: Napis wymagany zamiast znaku wymaganego, numer stanu automatu bez mnożenia

Status: część 1 przyjęta (2026-12-15, właściciel: „tak”) i część 3 przyjęta (2026-12-15, „przyjmuję część 3”),
obie zaimplementowane; część 2 odłożona (decyzja właściciela z 2026-12-15: „zamiast rezygnować odłóżmy go
w czasie”), wpisana do `docs/roadmap.md`.

## Kontekst

Pierwszy punkt planu v0.2.0 (`docs/roadmap.md`, „Po v0.1.0”) to szukanie wyrażenia, które zaczyna się klasą
znaków, a literał ma w środku. Pomiar na kodzie wydania (`docs/bench/2026-12-15-0cb6e9e.tsv`): szukanie
`[a-z]+@[a-z]+\.org` w 1 MB tekstu trwa 3,66 ms, w `coregex` 0,12 ms (30 razy krócej), w `go-re2` 2,2 ms.

Tekst pomiaru zawiera adresy, ale tylko z końcówką `.com`. ADR 0006 pamięta **znaki** wymagane, najwyżej trzy:
tu `@`, `.` i jedną z liter. Każdy z nich w tekście jest, więc automat czyta cały megabajt, choć ciągu `.org`
w tekście nie ma.

## Decyzja

### Część 1: napisy wymagane (zaimplementowana)

1. Program pamięta najwyżej trzy **napisy** wymagane zamiast trzech znaków. Napis wymagany to ciąg sąsiednich
   poddrzew konkatenacji, z których każde pasuje do dokładnie jednego napisu (znak, grupa wokół takiego ciągu,
   licznik `{n}` takiego ciągu). Najwyżej 64 bajty; dłuższy ciąg jest dzielony.
2. Alternatywa zostawia to, co wspólne dla wszystkich gałęzi: cały napis, gdy jest ten sam, a w przeciwnym
   razie te jego znaki, które pozostałe gałęzie też mają w napisach wymaganych (to, co dawał ADR 0006).
3. Gdy kandydatów jest więcej niż trzy, zostają te z najrzadszym znakiem (ta sama skala rzadkości co w ADR
   0006), a przy równych dłuższe. Napis zawarty w innym zapamiętanym nic nie dodaje i odpada.
4. Sprawdzenie i liczenie kroków bez zmian: `strings.Index` od pozycji startu, przy braku krok za każdy bajt.
   Wyrażenia z flagą `i` nie mają napisów wymaganych z liter (litera jest tam zbiorem dwóch znaków), jak dotąd.

Odpowiedzi się nie zmieniają; zmienia się liczba kroków tam, gdzie znaki wymagane były w tekście, a napisu nie
ma. Skrót `TestResultDigest` jest dlatego nowy; bez liczby kroków jest taki sam przed zmianą i po niej
(sprawdzone na drzewie `v0.1.0` i na drzewie roboczym).

### Część 2: szukanie od literału w środku (odłożona)

Część 1 pomaga tylko wtedy, gdy napisu wymaganego w tekście **nie ma**. Gdy jest, ale poza dopasowaniem
(np. `[0-9]+@[a-z]+\.com` w tekście pełnym adresów z literami), automat nadal czyta cały tekst, około 3,5 ns na
bajt. Rozwiązanie: wyrażenie `A · literał · B` szukać od wystąpień literału, w lewo automatem dla odwróconego
`A`, w prawo automatem dla `B`. Wymaga to:

- kompilacji odwróconego poddrzewa `A` do osobnego programu (bez kotwic i dużych liczników w `A`);
- trzeciego trybu automatu z tablicą przejść: start w jednym miejscu, akceptacja w dowolnym;
- strażnika pracy: gdy łączna praca wstecz przekroczy długość tekstu, wracamy do zwykłego automatu, żeby czas
  został liniowy (`x.*@` na tekście z wieloma `@` cofałoby się za każdym razem do początku);
- nowych testów różnicowych i fuzzera dla tej ścieżki.

Dotyczyłoby tylko pytania „czy pasuje”. Dla pozycji (`FindAll`) najwcześniejszy początek dopasowania nie wynika
z pierwszego wystąpienia literału, więc to osobny problem, bliższy punktowi 2 planu.

Rekomendacja: przyjąć część 1, a o części 2 zdecydować po dodaniu do `tools/bench` pomiaru, który ją pokazuje
(literał obecny, dopasowania brak). Dzisiejszy zestaw takiego przypadku nie ma, więc nie wiemy, ile
przegrywamy.

### Wynik pomiaru dla części 2 (2026-12-15)

`tools/bench` dostał dwa pomiary szukania w 1 MB, w których napisy wymagane w tekście są, a dopasowania nie
ma. Pięć przebiegów, wszystkie silniki, kod z samą częścią 1:

| Wyrażenie | goregexgo | `regexp` | `coregex` | `go-re2` | `regexp2` |
|---|---|---|---|---|---|
| `[0-9]+@[a-z]+\.com` | 0,88 ms | 11,7 ms | 0,60 ms | 2,2 ms | 11,4 ms |
| `[a-z]+@[a-z]+\.com[0-9]` | 3,67 ms | 17,7 ms | 1,91 ms | 2,2 ms | 72 ms |

Najgorszy przypadek to 1,9 raza wolniej niż `coregex` i 1,65 raza niż `go-re2`, a nie 30 razy. Automat
odwrócony jest więc dużą pracą dla mniejszej różnicy, niż zakładał plan, i **nie wchodzi do v0.2.0**; zostaje
w planie jako późniejsza optymalizacja. Spodziewany zysk: szukanie skacze między wystąpieniami literału, więc
w tych dwóch pomiarach czas spadłby szacunkowo do 0,2–0,5 ms (poniżej `coregex`); to szacunek, nie pomiar. Profil pokazał za to, że czas
tych przypadków to sama pętla automatu (około 3,5 ns na bajt), co prowadzi do części 3.

### Część 3: numer stanu automatu jako początek wiersza (zaimplementowana)

1. Numer stanu automatu z tablicą przejść to początek jego wiersza w tablicach przejść i kroków (numer kolejny
   razy liczba klas). Pętla dopasowania dodaje do stanu klasę znaku i czyta tablicę, bez mnożenia: następny
   stan zależy od poprzedniego przez jedno dodawanie i jeden odczyt.
2. Dwa stany szukania bez żywych wątków (po znaku innym niż #xA i po #xA) powstają razem z tablicami i mają
   stałe numery 0 i liczba klas, więc pętla rozpoznaje je jednym porównaniem zamiast odczytu z osobnej tablicy.
3. Po opróżnieniu tablic pierwszy nowy stan nie jest odrzucany z braku pamięci (flaga `fresh`), żeby przy
   bardzo małym limicie opróżnianie nie mogło się zapętlić.

Odpowiedzi i liczby kroków są te same co przed zmianą (skrót `TestResultDigest` się nie zmienia).

Sprawdzone i odrzucone po pomiarze: przejście i kroki w jednej tablicy (wolniej o 20%: dodatkowe przesunięcie
w łańcuchu stan–odczyt) oraz wyłączanie przeskoku do początku dopasowania, gdy przeskoki są krótkie (wolniej
o 5%).

### Czego nie robimy

- Znaku wymaganego dla liter bez rozróżniania wielkości (`payments received` z flagą `i`: 0,76 ms wobec
  0,51 ms `go-re2`). W zwykłym tekście obie wielkości litery są prawie zawsze obecne, więc sprawdzenie niczego
  nie rozstrzyga; zysk dałoby dopiero szukanie napisu bez rozróżniania wielkości, osobna praca.
- Przyspieszenia `total.*zzz` (0,92 ms wobec 0,62 ms `coregex`): oba napisy w tekście są i dopasowanie istnieje,
  czas to przejście automatu od `total` do `zzz`.

## Pomiar po części 3

MacBook Air M4 na zasilaczu, `tools/bench -candidates none`, mediana, drzewo robocze na `01e8ea2`, 2026-12-15
wieczorem. Walidacja: 7 przebiegów, „przed” to kod `01e8ea2` (jak v0.1.0) zmierzony w tych samych warunkach.
Pozostałe „przed”: `[a-z]+@…[0-9]` na kodzie z samą częścią 1 (5 przebiegów), `total.*zzz` i liczniki z pomiaru
v0.1.0 z 11:00; „po” dla szukania z 7 przebiegów, dla liczników z 3:

| Pomiar | przed | po |
|---|---|---|
| walidacja: kod pocztowy / NIP / data / kwota (200 wartości) | 4,0 / 5,0 / 5,0 / 5,2 µs | 4,0 / 4,6 / 4,6 / 5,0 µs |
| walidacja: numer rachunku / token | 9,7 / 6,6 µs | 7,9 / 6,0 µs |
| walidacja: tekst do 256 znaków / litery do 1000 znaków | 81 / 37 µs | 55 / 26 µs |
| szukanie `[a-z]+@[a-z]+\.com[0-9]` | 3,67 ms | 2,94 ms |
| szukanie `total.*zzz` | 0,92 ms | 0,62 ms |
| liczniki `a{1000}` / `(ab){50,500}` | 2,2 / 1,9 µs | 1,5 / 1,3 µs |

## Pomiar po części 1

MacBook Air M4 na zasilaczu, `tools/bench -runs 3 -filter search`, drzewo robocze na `01e8ea2`, 2026-12-15:
szukanie adresu 0,20 ms (było 3,66 ms; `coregex` 0,12 ms, `go-re2` 2,2 ms w pomiarze z 11:00). Pozostałe
pomiary grupy bez zmian. To pomiar roboczy; do README trafi pełny pomiar sześciu silników przed wydaniem
v0.2.0.

## Skutki

- `prog.Prog.Required` to napisy, nie znaki; `internal/prog/required.go` napisany od nowa.
- Wymaganie CORE-015 obejmuje napis wymagany; testy `TestRequired` (nowe przypadki), `TestRequiredString`,
  bez zmian `TestRequiredCharacter`.
- `internal/exec/dfa.go`: numer stanu jest początkiem wiersza; tablica `skip` znika.
- `tools/bench` ma 38 pomiarów (dwa nowe w grupie `search`); zapisany wynik w README ma 36 i zostaje do
  pełnego pomiaru przed v0.2.0.
- Kod biblioteki się zmienia, więc v0.2.0 wymaga nowej kampanii fuzzingu na swoim kodzie.
