# 0002 Liczniki bez kopiowania i kontrakt czasu toru bez nawrotów

Status: przyjęta · 2026-12-14 (właściciel: „przyjmuję ADR 0002”)

## Kontekst

ADR 0001 (pkt 8) wymaga, żeby `a{2147483647}` i liczniki zagnieżdżone nie kosztowały pamięci proporcjonalnej do
licznika, i odsyła decyzję tutaj. Dwa fakty wyznaczają pole:

- QT3 `cbcl-matches-038`: `matches('aaa', 'a{2147483647}')` ma dać `false`, nie błąd. Limit sprawdzany przy
  kompilacji („wyrażenie za duże”) tego przypadku nie przejdzie;
- w automacie bez nawrotów stan wątku z licznikiem to para (instrukcja, wartość licznika). Stanów jest tyle, ile
  instrukcji miałby program po skopiowaniu liczników, więc sama zamiana kopii na licznik nie skraca czasu
  w najgorszym razie: `(a|aa){1,100000}` ma po n znakach wątki z licznikami od n/2 do n.

## Decyzja

1. **Dwa sposoby kompilacji licznika `x{n,m}`** (poza `?`, `*`, `+`, które są zwykłym rozgałęzieniem i pętlą):
   - **kopie ciała**, gdy ciało nie pasuje do napisu pustego, a kopie zajmą najwyżej `ExpandLimit` instrukcji
     (tymczasowo 64). To szybka droga dla `\d{4}` i `[a-z]{2,3}`: program bez liczników, stan wątku to sama
     instrukcja;
   - **pętla z licznikiem w stanie wątku** w pozostałych przypadkach: trzy instrukcje niezależnie od n i m.
     Wątki w tej samej instrukcji z różnymi licznikami są różnymi stanami.
   Oba sposoby dają te same dopasowania i grupy (wymaganie CORE-012); test różnicowy i fuzzer wymuszają jeden
   i drugi i porównują wyniki.
2. **Koszt programu** (`Prog.Cost`) to liczba stanów, liczona arytmetycznie z nasyceniem, bez kopiowania.
   Liczba stanów odwiedzanych na jednej pozycji napisu nigdy go nie przekracza (sprawdza to test różnicowy).
3. **Kontrakt czasu toru bez nawrotów**: liczba kroków ≤ (długość napisu + 1) × min(koszt, `MaxStates`).
   `MaxStates` to limit stanów na jednej pozycji napisu (tymczasowo 262 144; pytanie 9). Skutki:
   - wyrażenie o koszcie w limicie **nigdy** nie daje błędu budżetu i ma gwarancję liniową jak dotąd;
   - wyrażenie o koszcie ponad limit kompiluje się i działa, dopóki liczniki rzeczywiście nie urosną; gdy
     urosną, dopasowanie kończy się błędem `budget`, nie zawieszeniem i nie wynikiem „nie pasuje”;
   - limitu kosztu przy kompilacji nie ma. Jest limit liczby instrukcji (`MaxProgram`) i zagnieżdżenia.
4. **Najkrótsze dopasowanie**: kompilacja liczy najmniejszą liczbę znaków dopasowania; napis krótszy nie pasuje
   bez żadnej pracy. To rozstrzyga `a{2147483647}` na `aaa`.
5. **Puste powtórzenia.** Ścieżka nie odwiedza tego samego stanu dwa razy na tej samej pozycji, więc:
   - w `x*` i `x+` powtórzenie, które nie zużyło znaku, jest odrzucane (pętla się kończy);
   - w pętli z licznikiem powtórzenie **nieobowiązkowe** (ponad n) puste jest odrzucane tak samo;
   - powtórzenie **obowiązkowe** może być puste. Gdy ciało pasuje do napisu pustego na każdej pozycji (ma pustą
     ścieżkę bez kotwic), pozostałe obowiązkowe uznaje się wtedy za puste i wątek może już tylko wyjść z pętli:
     zbiór dopasowywanych napisów się nie zmienia, a `(a*){2147483647}` nie liczy do dwóch miliardów. Gdy ciało
     jest puste tylko dzięki kotwicy (`(^|c){3}`), powtórzenia liczymy po jednym, bo puste powtórzenie jest
     możliwe tylko na niektórych pozycjach.
   F&O 5.6.1.3 zostawia pozycje grup przy pustych powtórzeniach implementacji; nasze są wyznaczone tą regułą
   i różnią się w takich wyrażeniach od pakietu `regexp` (`../differences.md`).
6. **Zagnieżdżenie pętli z licznikiem: najwyżej 4** (`MaxCounterDepth`). Głębsze daje błąd `too-large`. Liczą
   się tylko liczniki, które nie zostały skopiowane, więc potrzeba pięciu dużych liczników jeden w drugim.
   **Zmienione 2026-12-14 przez ADR 0004 (uzupełnienie po implementacji): najwyżej 8**, a pętlą z licznikiem
   jest też każde `*` i `+`, których ciało pasuje do napisu pustego.

## Rozważone i odrzucone

- **Tylko kopie z limitem rozmiaru** (tak jest dziś w `internal/xregex`): `a{2147483647}` daje błąd, QT3 nie
  przechodzi; kompilacja kosztuje pamięć proporcjonalną do licznika.
- **Limit kosztu przy kompilacji**: to samo zastrzeżenie co wyżej.
- **Zbiór liczników jako jeden wątek** (kolejka pozycji wejścia do pętli dla ciała jednoznakowego): dałoby
  prawdziwy czas liniowy dla `.*a{100000}`, ale kolejność pierwszeństwa między wejściami a pozostałymi wątkami
  wymaga konstrukcji, której poprawności nie umiem dziś wykazać. Zostaje jako możliwe przyspieszenie po
  pomiarach; kontrakt z punktu 3 go nie wyklucza.
  **Uzupełnienie 2026-12-14 (ADR 0006):** zrobione dla pytania „czy pasuje”, gdzie pierwszeństwo nie ma
  znaczenia; dla pozycji zostaje odrzucone z tego samego powodu.

## Skutki

- `a{2147483647}`, `(a{1000}){1000}{1000}` i wzorzec ze znaleziska KI-15 (goxsdgo) kompilują się do
  kilkunastu instrukcji.
- Wyrażenie z dużym licznikiem na długim napisie może skończyć się błędem `budget` tam, gdzie wariant na
  `regexp` odrzucał je już przy kompilacji. Odbiorca dostaje więc błąd później, ale tylko wtedy, gdy praca
  rzeczywiście przekracza limit.
- Stany z licznikami są dziś pamiętane w mapie, bez liczników w tablicy. Wyrażenia z dużymi licznikami są przez
  to wolniejsze na znak; pomiar i ewentualna zmiana struktury: etap 5.
- Wartości `ExpandLimit`, `MaxStates`, `MaxProgram` (262 144) i `MaxNesting` (1000) są tymczasowe (pytanie 9).
  Późniejsze zmiany: limity w ADR 0003; `ExpandLimit` 2 048 w ADR 0005 (kopie idą automatem z tablicą przejść).

## Stan pomiarów (2026-12-14, drzewo robocze na `df45f2f`, Go 1.26.6, darwin/arm64, MacBook Air M4)

- test różnicowy z `regexp`: 30 000 losowych drzew × 4 napisy w `go test`, oraz po 150 000 drzew na zarodkach
  1–5 (`GOREGEXGO_SEED`, `GOREGEXGO_CASES`): zero różnic poza opisanymi w `../differences.md`;
- `FuzzMatch`: 100 s, 2 procesy, 4 356 073 wykonania, binarka z instrumentacją pokrycia, bez znaleziska.
  Wcześniejszy przebieg (29 s) wskazał `(((^){38}){38}){38}`: błąd `budget` zgodny z punktem 3 (koszt ponad
  limit), wejście zostało w `internal/exec/testdata/fuzz` jako ziarno.
