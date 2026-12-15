# ADR 0006: Znak wymagany i duże liczniki w pytaniu „czy pasuje”

Status: przyjęty (2026-12-15, właściciel: „przyjmuję ADR 0006”); zaimplementowany w `a4728be` na polecenie
właściciela („rób znak wymagany i duże liczniki”), punkty 7 i 8 w `a5f6397`.

## Kontekst

Dwie słabości zostały po ADR 0005:

- porównanie z innymi silnikami (2026-12-14, `docs/bench/2026-12-14-candidates.tsv`) pokazało, że `coregex`
  odpowiada na `(a*)*b` w napisie bez `b` w 10 ns, a my czytamy cały napis (14 µs na 10 000 znaków);
- licznik zbyt duży na kopie (ponad 2 048 instrukcji) mnożył wątki przez wartości licznika. Sesja goxsdgo
  zgłosiła `([^a]{0,1200}){0,70}` na 420 znakach (`budget`) i 83 błędy `budget` na 264 280 losowych parach;
  `.{0,65535}b` szukane w 70 000 znaków kończyło się błędem po 1,35 s. ADR 0002 odłożył „zbiór liczników jako
  jeden wątek”, bo nie umieliśmy wykazać poprawności kolejności pierwszeństwa.

Obie odmiany pytają głównie „czy pasuje”: XSD wyłącznie, XPath w `fn:matches`. Tam pierwszeństwo wątków nie ma
znaczenia i to otwiera drogę.

Rodowód: usuwanie stanów, których przyszłość zawiera się w przyszłości innego stanu, to pomysł antyłańcuchów
(De Wulf, Doyen, Henzinger, Raskin, CAV 2006); jeden wątek niosący zbiór wartości licznika jako kolejkę ze
wspólnym przesunięciem to pomysł automatów ze zbiorami liczników (Turoňová, Holík, Lengál, Saarikivi, Veanes,
Vojnar, OOPSLA 2020). Oba artykuły są w `docs/provenance.md`. Konstrukcje niżej wyprowadziliśmy z semantyki
naszych pętli z licznikiem; artykułów nie mieliśmy przy tym otwartych, a kodu towarzyszącego drugiemu ani kodu
żadnego silnika nie czytaliśmy.

## Decyzja

1. **Znak wymagany** (`internal/prog/required.go`). Kompilacja wyznacza z drzewa znaki, które występują
   w każdym dopasowaniu: znak o jednym punkcie kodowym wymaga siebie, konkatenacja sumuje, alternatywa zostawia
   część wspólną, licznik o minimum co najmniej 1 dziedziczy po ciele, reszta nie wymaga niczego. Program
   pamięta najwyżej trzy, od najrzadszych w zwykłym tekście (spoza ASCII, interpunkcja, wielkie litery
   i cyfry, małe litery, odstęp). **Szukanie** sprawdza je przed uruchomieniem toru (`strings.Index` od pozycji
   startu): gdy któregoś brakuje, odpowiedź to „brak dopasowania”. Dotyczy obu torów, także toru z nawrotami.
   Dopasowanie całego napisu sprawdza je tylko dla napisów od 64 bajtów: krótką wartość szybciej jest
   przeczytać, a w długiej dodatkowe szukanie bajtu kosztuje ułamek czytania jej automatem.
2. **Kroki przy znaku wymaganym**: krok za każdy bajt od pozycji startu do końca napisu, tak jak przy przeskoku
   do początku dopasowania; budżet mniejszy od tej liczby daje błąd `budget`. Gdy znaki są w napisie,
   sprawdzenie nie kosztuje kroków. Liczba kroków nadal zależy tylko od wyrażenia i napisu (DET-004).
3. **Dominacja stanów z licznikami** (`Machine.visited`). Dla pętli `x{n,m}` o skończonym m dwa wątki w tej
   samej instrukcji, różniące się tylko wartością licznika, obie co najmniej n, nie są równorzędne: wątek
   z mniejszą wartością może wszystko, co drugi (wyjść może każdy, a powtórzeń zostało mu więcej). Dowód przez
   symulację: licznik jest czytany tylko w decyzji pętli i zwiększany na końcu powtórzenia, a obie operacje
   zachowują relację. Stąd:
   - wątek zdominowany przez wątek o **wyższym pierwszeństwie** jest odrzucany, tak jak wątek w tym samym
     stanie. Nie zmienia to wyniku z pozycjami: gdyby wątek odrzucony dawał dopasowanie, dominujący dałby je tą
     samą drogą z wyższym pierwszeństwem;
   - w pytaniu bez pozycji wątek dominujący usuwa zdominowane także wtedy, gdy przyszedł po nich.
   Przy kilku licznikach porównujemy wektory; dla jednego klucza stanu pamiętamy najwyżej cztery wzajemnie
   nieporównywalne, kolejne trafiają do zbioru stanów dokładnych (bez dominacji, poprawnie, tylko wolniej).
   Licznik poniżej n, licznik bez górnej granicy i wartość „tylko wyjście” porównujemy dokładnie.
4. **Zbiór liczników** (`counterSet`). Pętla, której ciało to jeden znak i która nie leży w innej pętli
   z licznikiem, ma w pytaniu bez pozycji jeden wątek na wszystkie wartości licznika: kolejkę numerów znaków,
   na których do pętli wchodzono. Wartość licznika wejścia to liczba znaków od tego wejścia, więc zużycie znaku
   zwiększa wszystkie naraz. Wyjście jest możliwe, gdy najstarsze wejście ma co najmniej n; wejście, które
   osiągnęło m, wypada z przodu kolejki; z wejść o wartości co najmniej n zostaje najmłodsze (punkt 3). Krok
   kosztuje stałą pracę, a kolejka ma najwyżej n+1 wejść.
5. **Tylko dla programów bez automatu z tablicą przejść** (liczniki powyżej 256). Programy z automatem
   korzystają z punktu 3 w domknięciu przejść (mniejsze jądra stanów), z punktu 4 nie.
6. **Zbiór stanów odwiedzonych na pozycji** to własna tablica z adresowaniem otwartym (`statetab.go`) zamiast
   mapy języka.

7. **Pytanie przed pozycjami** (dopisane po `a4728be`, po zgłoszeniu sesji goxpath3go: `tokenize` z
   `(a{1,300}){1,300}c` na 10 000 znaków bez dopasowania kończyło się błędem `budget` po 4,6 s). Dla programu
   z licznikami `Search` i `FindAll` z pozycjami pytają najpierw torem bez pozycji, czy dopasowanie w ogóle
   jest; gdy go nie ma, odpowiedź jest gotowa (ten przypadek: 0,3 s, bez błędu). Kroki obu przejść liczą się
   do jednego budżetu. Programy bez liczników tego nie robią: tam tor z pozycjami nie mnoży stanów,
   a dodatkowe przejście spowolniłoby gęste krótkie dopasowania.
8. **Tablica stanów czyta przy szukaniu miejsca tylko skrót klucza** (8 bajtów na wpis), a klucz porównuje, gdy
   skrót się zgadza: tor z licznikami jest przez to o około jedną trzecią szybszy.

## Czego to nie zmienia

- **Pozycje** (`FindAll`, grupy) przy dużym liczniku szukanym w dowolnym miejscu długiego napisu: wątek
  z wcześniejszego początku ma wyższe pierwszeństwo i większy licznik, więc nikogo nie dominuje, a zbiór
  liczników nie niesie pozycji grup. `.{0,65535}b` w `FindAll` na 70 000 znaków nadal kończy się błędem
  `budget`, gdy dopasowanie w napisie jest (gdy go nie ma, rozstrzyga punkt 7). To samo ograniczenie co
  dotąd, nie nowe.
- **Licznik dokładny o ciele dłuższym niż znak** (`(a|aa){12000}` na kilkunastu tysiącach znaków): wartości
  poniżej n są nieporównywalne, stanów jest tyle, ile wartości; zostaje limit stanów i błąd `budget`.
- **Duże liczniki zagnieżdżone** (`(x{3000}y){3000}`): pętla wewnętrzna nie dostaje zbioru (punkt 4), działa
  dominacja.

## Rozważone i odrzucone

- **Znak wymagany także dla krótkich wartości przy dopasowaniu całego napisu**: dodatkowe przejście przez
  krótką wartość kosztuje więcej, niż oszczędza; walidacja krótkich wartości to nasz najczęstszy przypadek.
- **Zbiór znaków wymaganych zamiast pojedynczych znaków** (np. `[aA]` przy fladze `i`): szukanie zbioru bajt po
  bajcie jest kilkadziesiąt razy wolniejsze niż szukanie jednego bajtu; do rozważenia po pomiarach.
- **Zbiory liczników z pozycjami grup**: każde wejście miałoby własne pozycje i własne pierwszeństwo; to
  konstrukcja, której poprawności nadal nie umiemy wykazać (ADR 0002).
- **Automat z tablicą przejść dla dużych liczników**: wartości licznika mnożyłyby stany automatu.

## Skutki

- Pomiary na drzewie roboczym (MacBook Air M4, jedno wywołanie, czas zegarowy orientacyjny):

  | Wyrażenie | Napis | Przed | Po |
  |---|---|---|---|
  | `([^a]{0,1200}){0,70}` (XSD) | 420 znaków | `budget` po 29 ms | pasuje, 0,2 ms |
  | `([^a]{0,1200}){0,70}` (XSD) | 84 000 znaków | `budget` | pasuje, 37 ms |
  | `.{0,65535}b`, `MatchString` | 70 002 znaki | `budget` po 1,35 s | pasuje, 7 ms |
  | `x{3000}`, `MatchString` | 100 000 × `x` | 0,4 s | 0,2 ms |
  | `(a\|aa){1,100000}` (XSD) | 100 000 × `a` | `budget` | pasuje, 27 ms |
  | `(a*)*b`, szukanie | 10 000 × `a` | 14 µs | patrz pomiar `tools/bench` |

- Testy: `TestRequired`, `TestRequiredCharacter`, `TestLargeCounterAnswers`; `check` w teście różnicowym
  i w `FuzzMatch` porównuje teraz także odpowiedź toru bez automatu (dominacja i zbiory) z odpowiedzią
  z pozycjami, również na potrojonym napisie. Pięć celowo wprowadzonych błędów w nowym kodzie (granice wyjścia
  i wypadania z kolejki, kierunek dominacji, licznik poniżej minimum) test różnicowy wykrywa.
- Testy, które liczyły na brak znaku wymaganego w napisie albo na licznik z przedziałem (`TestBacktrackBudget`,
  `TestStateLimit`, `TestBacktracking`, `TestDefaultStepBudget`, `TestBudgetError`), dostały napis ze znakiem
  na początku albo licznik dokładny: sprawdzają to samo co dotąd.
- Nowe wymagania: CORE-015, CORE-016, SAFE-011.
- Liczba kroków zmienia się dla szukania bez znaku wymaganego i dla programów z licznikami. Odbiorca, który
  porównuje kroki z zapisanymi wartościami, musi je przeliczyć (goxpath3go zgłosiło, że takich testów nie ma).
