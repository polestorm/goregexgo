# ADR 0009: Tańsza kompilacja i pierwsze użycie

Status: przyjęty (2026-12-15, właściciel: „przyjmuję ADR 0009”) i zaimplementowany; punkt 3 planu v0.2.0.

## Kontekst

Wyrażenie skompilowane dla kilku wartości (walidator, który widzi schemat raz) było do 1,7 raza wolniejsze niż
w `regexp` i do 11 razy niż w `regexp2` (`docs/bench/2026-12-15-0cb6e9e.tsv`). Profil: czas szedł głównie na
przydziały pamięci i odśmiecanie (wyliczenie kilkudziesięciu słów: kilkaset przydziałów na kompilację), nie na
sam algorytm.

## Decyzja

Zmieniają się struktury danych, nie algorytm: odpowiedzi, pozycje i liczby kroków są te same (skrót
`TestResultDigest` bez zmian).

1. **Zbiór znaków** instrukcji jest za wskaźnikiem (`prog.CharSet`), a kopie ciała licznika dzielą jeden.
2. **Listy pól do skierowania** w kompilatorze są zapisane w samych tych polach, bez osobnych tablic.
3. **Klasy znaków** liczymy z podpisów bitowych, gdy zbiorów jest mniej niż 64; dawny sposób zostaje dla
   większej liczby, a `TestClassesAgree` porównuje oba.
4. **Napisy wymagane** powstają w jednym przejściu po drzewie (w ADR 0007 każdy poziom zagnieżdżenia czytał
   poddrzewo od nowa).
5. **Parser** przydziela węzły, listy i zbiory blokami.
6. **Stany automatu** znajduje własna tablica skrótów na zapisanych już jądrach zamiast słownika z kluczem
   tekstowym; pierwsze wiersze tablic powstają jednym przydziałem (najwyżej 32 KB).
7. **Maszyny** (pamięć robocza dopasowania): pierwsze wywołania wyrażenia używają jednego miejsca zamiast
   `sync.Pool`. Pula przejmuje na stałe po 64 wywołaniach, po napisie dłuższym niż 4 KB albo gdy dwa wywołania
   się spotkają, więc wyrażenie w stałym użyciu nie dzieli jednej komórki pamięci między gorutyny.

## Poprawiony błąd

Bajt, który nie jest poprawnym UTF-8, czytamy jako U+FFFD, więc znak U+FFFD wpisany w wyrażeniu do niego pasuje.
Szukanie napisu wymaganego (od ADR 0006) i początku dopasowania (od ADR 0005) porównywało jednak bajty i takiego
miejsca nie widziało: `a*` z U+FFFD i `b` w odmianie XSD odpowiadało „tak” na krótkim napisie i „nie” od 64 bajtów.
Błąd jest w v0.1.0; dotyczy tylko tekstu, który nie jest poprawnym UTF-8. U+FFFD nie wchodzi już do takich
napisów (`TestInvalidUTF8`).

## Pomiar

MacBook Air M4 na zasilaczu, `tools/bench -runs 5`, drzewo robocze na `58b7bc7`, 2026-12-15 wieczorem. `regexp`
z tego samego przebiegu, `regexp2` z wcześniejszego przebiegu grupy; v0.1.0 to zapisany pomiar z 11:00.

| Kompilacja i 20 wartości (ostatnia: 2) | v0.1.0 | teraz | `regexp` | `regexp2` |
|---|---|---|---|---|
| kod pocztowy | 2,8 µs | 2,0 µs | 2,4 µs | 3,3 µs |
| NIP | 6,3 µs | 4,2 µs | 6,0 µs | 8,2 µs |
| data | 11,8 µs | 7,3 µs | 6,7 µs | 8,6 µs |
| kwota | 9,8 µs | 6,1 µs | 20,4 µs | 7,7 µs |
| numer rachunku | 8,8 µs | 5,0 µs | 9,5 µs | 5,0 µs |
| token ze znaków nazw | 19,7 µs | 17,0 µs | 58 µs | 6,9 µs |
| tekst do 256 znaków | 80 µs | 23 µs | 75 µs | 18 µs |
| wyliczenie 24 słów | 25,1 µs | 15,1 µs | 12,8 µs | 14,0 µs |
| litery do 1000 znaków | 227 µs | 90 µs | 214 µs | 20 µs |

Zostaje wolniej niż `regexp` w dwóch pomiarach z dziewięciu (data 1,1 raza, wyliczenie 1,2 raza) i niż `regexp2`
w czterech (do 4,6 raza; numer rachunku na równi): liczników nie kopiuje, więc kompilacja `{1,1000}` nic go nie
kosztuje.

Koszt: wywołanie na krótkiej wartości jest dłuższe o około 0,5 ns (1–5%) przez sprawdzenie, skąd wziąć maszynę.

## Skutki

- Rozpraszanie w tablicy skrótów jest stałe (bez losowego ziarna), tak jak w tablicy stanów z ADR 0006; liczbę
  stanów ogranicza limit 1 MB na tablice automatu.
- Kod biblioteki się zmienia, więc v0.2.0 wymaga kampanii fuzzingu, także `FuzzParse`.
