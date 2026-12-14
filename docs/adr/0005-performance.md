# ADR 0005: Wydajność — automat z tablicą przejść, kopie liczników, przeskok do początku dopasowania

Status: przyjęty (2026-12-14, właściciel: „przyjmuję proponowane ADR”); zaimplementowany w `1fd3de3`

## Kontekst

Etap 5 wymaga pomiaru względem `regexp` (kryterium 10 ADR 0001), a etap 4 pokazał, gdzie jesteśmy wolni:
goxsdgo zmierzyło walidację JPK o 4–5% wolniejszą niż na `regexp`, goxpath3go 16 s w jednym wywołaniu dla
wyrażenia z licznikami. Pierwszy pomiar narzędziem `tools/bench` (2026-12-14, przed zmianami): walidacja
krótkich wartości 1,0–2,5 razy wolniej niż `regexp`, liczniki 3,6–13 razy wolniej, szukanie stałego napisu
67 razy wolniej, `(a*)*b` 11 razy wolniej.

Rodowód: wszystko niżej to konstrukcje z podręczników teorii automatów (konstrukcja podzbiorów liczona leniwie,
klasy równoważności znaków) i własne pomiary; kodu ani opisów cudzych silników nie czytaliśmy.

## Decyzja

1. **Automat z tablicą przejść dla pytania „czy pasuje”** (`internal/exec/dfa.go`). `MatchString` nie potrzebuje
   pozycji ani pierwszeństwa, więc stan automatu to zbiór stanów wątków toru bez nawrotów po zużyciu znaku,
   z kontekstem kotwic (początek napisu, poprzedni znak #xA, tryb szukania). Przejście dla klasy znaków liczymy
   przy pierwszym użyciu tym samym kodem, którym liczy tor bez nawrotów, i zapamiętujemy. Znaki są podzielone
   na klasy równoważności programu (`internal/prog/classes.go`), koniec napisu jest osobną klasą. Program
   z więcej niż 512 klasami nie dostaje automatu.
2. **Kroki nie zależą od zawartości tablic.** Każde przejście ma zapisany koszt: liczbę stanów odwiedzonych przy
   jego wyliczeniu. Koszt jest doliczany także wtedy, gdy przejście jest już w tablicy. Liczba kroków zależy
   więc tylko od wyrażenia, napisu i rodzaju wywołania (wymaganie DET-004), budżet kroków i limit stanów
   działają jak dotąd, a to samo wywołanie nie może raz zmieścić się w budżecie, a raz nie. Cena: krok przestał
   być miarą czasu. Wywołanie, które trafia w zapamiętane przejścia, „zużywa” tyle kroków co pierwsze, choć
   trwa ułamek tego czasu; budżet jest przez to ostrożniejszy, nigdy luźniejszy.
3. **Pamięć tablic: 1 MB na maszynę** (`defaultDFAMemory`), po przekroczeniu tablice są opróżniane i budowane od
   nowa. Maszyna to egzemplarz na gorutynę z puli wyrażenia, więc wyrażenie używane z wielu gorutyn ma kilka
   tablic. Wyrażenie, które co znak tworzy nowy stan, pracuje wtedy mniej więcej tak jak tor bez nawrotów,
   a gwarancja czasu liniowego zostaje, bo koszt wyliczenia przejścia jest ograniczony tak samo.
4. **Kopie liczników do 2 048 instrukcji** (`ExpandLimit`, dotąd tymczasowo 64, ADR 0002). Licznik rozwinięty
   w kopie nie ma liczników w stanie wątku, więc idzie automatem; `.{1,256}` przeszło z 12 razy wolniej na 2,5
   razy szybciej niż `regexp`. Program jest większy (do 2 048 instrukcji na licznik, razem nadal do limitu
   262 144), ale jego koszt, czyli ograniczenie liczby stanów, jest ten sam.
5. **Małe liczniki w stanie automatu.** Program z pętlami z licznikiem dostaje automat, gdy żaden licznik nie
   przekracza 256; rekord stanu to wtedy instrukcja, poziom pustego powtórzenia i liczniki. To obejmuje pętle
   o pustym ciele (`(a*)*`, `(a?){30}`), które od ADR 0004 są zawsze pętlami z licznikiem. Większe liczniki
   zostają w torze bez nawrotów ze słownikiem stanów: ich wartości mnożyłyby stany automatu bez końca.
6. **Przeskok do początku dopasowania** (`internal/prog/first.go`). Dla programu, który nie pasuje do napisu
   pustego, kompilator liczy zbiór znaków, od których dopasowanie może się zacząć, i wspólny początek (ciąg
   pojedynczych znaków). Gdy przy szukaniu nie żyje żaden wątek, tor bez nawrotów i automat przeskakują do
   najbliższej takiej pozycji (`strings.Index` dla wspólnego początku). Przeskoczony bajt kosztuje jeden krok.
7. **Tor z pozycjami bez alokacji na wątek.** Pozycje grup leżą w dwóch płaskich tablicach (po jednej na listę
   wątków) zamiast w osobnej alokacji na każdy zapis; program bez liczników ma własną pętlę z małym wątkiem
   (`internal/exec/slim.go`); `FindAll` zbiera pozycje w pamięci maszyny i alokuje wynik raz.

## Odrzucone

- **Automat także dla pozycji** (koniec dopasowania automatem, początek drugim przebiegiem wstecz): wymaga
  automatu z pierwszeństwem i programu odwróconego. Do rozważenia po v0.1.0; dziś `FindAll` z gęstymi krótkimi
  dopasowaniami jest o około jedną czwartą wolniejszy niż `regexp`.
- **Kroki liczone tylko za wyliczone przejścia**: szybszy przebieg „kosztowałby” mniej, ale liczba kroków
  zależałaby od historii maszyny, a maszyny pochodzą z puli. Ten sam program i napis dawałby raz wynik, raz
  błąd `budget`.
- **Jedna tablica dzielona między gorutyny**: wymaga blokady albo publikowania niezmiennych migawek; do
  rozważenia, jeśli pamięć na maszynę okaże się problemem u odbiorców.

## Skutki

- Pomiar po zmianach: `docs/bench/2026-12-14.tsv`, opis w `docs/methodology.md`. W 29 z 36 pomiarów jesteśmy
  szybsi niż `regexp`; wolniejsi w `FindAll` z gęstymi krótkimi dopasowaniami (1,24) i w części pomiarów
  „kompilacja i pierwsze użycie” (do 1,81).
- Bez zmian zostają przypadki, których `regexp` w ogóle nie kompiluje: licznik powyżej 2 048 kopii przy
  szukaniu w dowolnym miejscu (`.{0,65535}b` na 70 000 znaków: błąd `budget` po 1,35 s) i zagnieżdżone duże
  liczniki z listy sesji goxsdgo (`([^a]{0,1200}){0,70}` na 420 znakach: `budget` po 29 ms). To nadal słownik
  stanów z licznikami; zmiana jego struktury jest osobnym krokiem.
- Znalezisko po drodze: po przeskoku tor bez nawrotów zostawiał znaczniki odwiedzin z poprzedniej pozycji
  i gubił dopasowanie zaczynające się od kotwicy. Wykrył je test różnicowy na zarodku 3, przed commitem.
- Nowe wymagania: CORE-014 (odpowiedź automatu równa odpowiedzi toru z pozycjami) i DET-004 (kroki nie zależą
  od historii maszyny); testy `TestAutomatonAgrees`, `TestAutomatonLimits`, rozszerzone `check` w teście
  różnicowym (cały napis bez pozycji, szukanie od środka napisu).

## Rozstrzygnięcia właściciela (2026-12-14)

1. ADR przyjęty, w tym zmiana znaczenia kroku (punkt 2) i próg kopii 2 048 (punkt 4).
2. Kandydaci do porównania poza `regexp` (pytanie 6): „możesz też sprawdzić inne biblioteki, jeżeli istnieją”.
   `tools/bench` mierzy od tego dnia także `grafana/regexp`, `coregex`, `go-re2` i `regexp2`, uruchamiane jako
   czarne skrzynki (kodu nie czytamy); wersje i wyniki: `docs/methodology.md`.
