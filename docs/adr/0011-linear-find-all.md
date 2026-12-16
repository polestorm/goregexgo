# ADR 0011: `FindAll` liniowy: wątki bez szans na dopasowanie odpadają od razu

Status: przyjęty (2026-12-16, właściciel: „zgoda na (a) + (c)”) i zaimplementowany; na wniosek właściciela
(„proponuję wdrożyć tę sprytną poprawkę […] aby nie szukać wiele razy tego samego”). Rozwija ADR 0010.

## Kontekst

Każde pojedyncze szukanie jest liniowe, ale `FindAll` bywa kwadratowy. Wyrażenie `a.*b|a` na napisie
„aaa…” bez „b”: na każdym „a” prawa gałąź już pasuje, lecz lewa ma pierwszeństwo, więc szukanie czyta do
końca wiersza, czy nie znajdzie się „b”. Potem oddaje samo „a”, a następne szukanie czyta tę samą resztę od
nowa (2026-12-16, `cd49a27`: 1 000 znaków to 1,5 mln kroków, 4 000 znaków to 24 mln). Tak samo zachowuje się
każde wyrażenie, w którym mocniejsza gałąź może czytać daleko i przegrać.

Szukanie czyta za daleko, bo nie wie, że wątek nie ma już szans. Przebieg wstecz z ADR 0010 tę wiedzę
zdobywa: czytając od końca, automat wie, które miejsca wyrażenia mogą jeszcze dojść do dopasowania od danej
pozycji. Dziś zostawia z tego tylko jeden bit na pozycję (czy zaczyna się tam dopasowanie).

## Decyzja

1. **Automat wstecz po programie, nie po programie odwróconym.** Stan automatu na pozycji p to zbiór
   instrukcji znaku programu (miejsc, w których stoi wątek), z których od p da się dojść do dopasowania.
   Przejście dla znaku przed p liczy domknięcie tak samo jak tor do przodu, z kotwicami sprawdzanymi wprost
   na pozycji. Program odwrócony z ADR 0010 (`internal/prog/reverse.go`) przestaje być potrzebny. Mapa
   początków powstaje z tego samego przebiegu: p jest początkiem, gdy domknięcie startu na p trafia w zbiór
   albo w dopasowanie.
2. **Zapis stanu dla każdej pozycji.** Przebieg wstecz zapisuje numer stanu dla każdej pozycji (4 bajty na
   bajt napisu). Numery muszą być stałe przez całe wywołanie, więc gdy tablice automatu przekroczą limit
   pamięci w trakcie przebiegu, wywołanie idzie dawnym torem (jak dziś przy limicie stanów).
3. **Odcinanie wątków.** Szukanie od zaznaczonego początku dopisuje wątek stojący na instrukcji znaku tylko
   wtedy, gdy ta instrukcja należy do stanu zapisanego dla jego pozycji (wyszukiwanie binarne w jądrze stanu).
   Wtedy każdy żywy wątek może jeszcze dojść do dopasowania. Gdy więc padnie dopasowanie, a mocniejsze wątki
   żyją, któryś z nich na pewno da dłuższe dopasowanie. Szukanie kończy się zaraz za końcem dopasowania, które
   oddaje, i niczego nie czyta drugi raz.
4. **Granica.** Każdą pozycję czytają najwyżej przebieg wstecz i jedno szukanie do przodu (plus pozycja za
   końcem dopasowania). Całe `FindAll` ma więc najwyżej około 2 × (długość napisu + 1) × koszt programu
   kroków, a nie (długość)² × koszt. To nowe wymaganie w `requirements/safety.md`, z testem na `a.*b|a`
   i podobnych wyrażeniach.
5. **Pamięć.** Dla napisu do 1 MiB tablica numerów stanów ma 4 MiB, mapa początków 128 KiB. To nadal stała,
   niezależna od napisu (SAFE-002), ale 32 razy więcej niż w ADR 0010. Do wyboru:
   - **(a)** limit 1 MiB, 4 MiB na maszynę; tablica zwalniana po wywołaniu, gdy przekracza 64 KiB, żeby pula
     maszyn nie trzymała jej bez potrzeby;
   - **(b)** limit 256 KiB napisu, 1 MiB tablicy; dłuższe napisy dawnym torem (nadal kwadratowym w takich
     wyrażeniach jak `a.*b|a`);
   - **(c)** numery 16-bitowe, gdy automat ma mniej niż 65 536 stanów (prawie zawsze): 2 MiB dla 1 MiB napisu.

   Rekomendacja: (a) razem z (c), czyli 2 MiB w zwykłym przypadku i 4 MiB najwyżej.
6. **Zakres jak w ADR 0010:** `FindAll` w odmianie XPath, programy bez liczników w stanie wątku i bez odwołań
   wstecznych. Wyrażenia z tablicą jednego wątku (ADR 0008) mają już własną ochronę liniowości, więc zostają
   przy niej.

## Czego nie robimy

- Napisów dłuższych niż limit nie dzielimy na kawałki z odtwarzaniem stanów. Można to dodać później, gdy
  pomiar pokaże potrzebę.
- Wyrażeń z licznikami w stanie wątku i z odwołaniami wstecznymi ADR nie obejmuje. Te drugie mają budżet
  kroków toru z nawrotami.

## Testy

- Wszystkie testy ADR 0010 (mapa wprost, `FindAll` z mapą i bez, kontrola ujemna kotwic) na nowym automacie.
- Test zbioru wprost: dla losowych drzew i napisów instrukcja należy do stanu na pozycji p dokładnie wtedy,
  gdy wątek postawiony tam dochodzi do dopasowania (próba wprost).
- Test liniowości: `a.*b|a`, `(a|ab)*c|a`, `a[^\n]*b|a` w trybie `s` i podobne; kroki `FindAllSteps` rosną
  liniowo z długością napisu.
- `FuzzMatch` porównuje z dawnym torem (już po ADR 0010).

## Źródła

Zbiór stanów, z których osiągalne jest dopasowanie, to zwykła osiągalność w grafie automatu z odwróconymi
krawędziami (Hopcroft, Motwani, Ullman, rozdz. 4.2, jak w ADR 0010). Odcinanie wątków bez szans wypracowane
z naszego modelu programu. Cudzych silników nie czytamy.

## Skutki

- `FindAll` liniowy dla objętych wyrażeń, także przy mocniejszej gałęzi, która czyta daleko i przegrywa.
- Szybciej także w zwykłych przypadkach: wątki, które nie dojdą do dopasowania (np. pętla `[a-z]+` w słowie
  bez „e ” na końcu), odpadają od razu.
- Mniej kodu niż w ADR 0010 (bez kompilacji programu odwróconego), więcej pamięci.
- Nowy fuzzing przed wydaniem, jak przy każdej zmianie kodu biblioteki.

## Po implementacji (2026-12-16)

- Kod: `internal/exec/back.go` (automat wstecz, mapa, numery stanów 16- albo 32-bitowe, `alive`), odcinanie
  w `addSlim` (`internal/exec/slim.go`). Tablica numerów większa niż 64 KiB jest zwalniana po wywołaniu.
- Krok przejścia wstecz to liczba instrukcji odwiedzonych przy jego wyliczeniu (domknięcia i instrukcje
  znaku), najwyżej 2 × koszt programu. SAFE-001 i nowe SAFE-012 w `requirements/safety.md`.
- Testy: `TestMarksAgree`, `TestMarksLongInput`, `TestMarksSteps`, `TestFindAllLinear` (`a.*b|a`,
  `(a|ab)*c|a`, `([a-z]+).*!|([a-z])` na 1 000, 10 000 i 100 000 literach; dla `a.*b|a` 15 003 kroki na
  1 000 liter, wcześniej 1,5 mln). Kontrole ujemne: zepsuta kotwica wywraca `TestMarksAgree`; bez odcinania
  `TestFindAllLinear` nie kończy się w 2 minuty.
- Skrót `TestResultDigest`: `103063ad…`. Skrót bez kroków taki sam jak na `cd49a27` (v0.2.0).

Pomiar (2026-12-16, drzewo robocze na `cd49a27`, M4, tekst 4 KB jak w ADR 0010, mediana z 3 przebiegów
`go test -bench`):

| Wyrażenie | `cd49a27` | ADR 0010 | ADR 0011 |
|---|---|---|---|
| `([a-z]+)e ` | 150 µs | 34,6 µs | 37,1 µs |
| `[a-z]+ing` | 49,5 µs | 6,5 µs | 8,7 µs |
| `(\w+)\s(\w+)` (tablica jednego wątku) | 20,6 µs | 21,5 µs | 21,0 µs |
| `(a\|b)+c` | 5,2 µs | 4,9 µs | 4,9 µs |

Zapis numerów stanów i sprawdzanie wątków kosztują trochę względem samej mapy. W zamian `FindAll` jest liniowy.
