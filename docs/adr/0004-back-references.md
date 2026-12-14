# 0004 Odwołania wsteczne: tor z nawrotami i budżet kroków

Status: **przyjęta** · 2026-12-14 (właściciel: „Zgoda, przyjmuję ADR”, z obiema propozycjami z sekcji „Do decyzji”: budżet 2²⁴ kroków na wywołanie, jeden budżet na całe `FindAll`)

## Kontekst

ADR 0001 (pkt 5 i 6) ustalił dwa tory: wyrażenie bez odwołań wstecznych idzie torem bez nawrotów (etap 1),
wyrażenie z odwołaniem torem z nawrotami pod budżetem kroków. Dziś parser czyta i sprawdza odwołania, a kompilator
odrzuca je kodem `back-reference`. Na liście `testdata/qt3-matches-re.known` czeka 18 przypadków QT3.

Dopasowanie z odwołaniami wstecznymi jest problemem NP-trudnym, więc gwarancji czasu liniowego dać się nie da.
Dajemy inną: **wywołanie kończy się po ograniczonej liczbie kroków i z ograniczoną pamięcią; gdy to nie
wystarcza, zwraca błąd `budget`, nigdy odpowiedź „nie pasuje” i nigdy się nie zawiesza** (kryterium 5).

## Decyzja

1. **Wybór toru jest statyczny.** Wyrażenie z co najmniej jednym odwołaniem idzie torem z nawrotami, każde inne
   torem bez nawrotów. Wywołujący może to odczytać (`Regexp.Backtracks() bool`, wymaganie SAFE-008). Kod
   `back-reference` znika (nie był wydany).
2. **Jeden program dla obu torów.** Kompilator dostaje instrukcję odwołania (numer grupy, flaga `i`) i znacznik
   programu „ma odwołania”. Tor z nawrotami wykonuje ten sam program co tor bez nawrotów, w tej samej kolejności
   priorytetów (najpierw pierwsza gałąź rozgałęzienia), więc reguły „pierwsza alternatywa wygrywa”, liczników
   zachłannych i leniwych oraz pozycji grup są wspólne z definicji.
3. **Pętle o pustym ciele.** Tor bez nawrotów kończy cykle bez postępu dzięki usuwaniu powtórzonych stanów; tor
   z nawrotami tego nie ma. Dlatego w programie z odwołaniami każda pętla, której ciało może dopasować napis
   pusty, także `*` i `+`, jest kompilowana jako pętla z licznikiem z ADR 0002: iteracja nieobowiązkowa, która
   niczego nie zużyła, ginie. Reguła jest ta sama co w torze bez nawrotów, więc oba dają te same wyniki
   (wymaganie CORE-003). Limit czterech zagnieżdżonych liczników w torze z nawrotami nie obowiązuje, bo wartości
   liczników nie są tam częścią klucza stanu.
4. **Wykonanie bez rekurencji.** Stos nawrotów jest jawny (wycinek), z dziennikiem cofania dla pozycji grup
   i liczników. Głębokość wzorca ani długość napisu nie zużywają stosu Go.
5. **Znaczenie odwołania** (F&O 3.1, 5.6.1): `\N` pasuje do ciągu znaków, który grupa N dopasowała ostatnio;
   grupa, która nie brała udziału w dopasowaniu, daje napis pusty; z flagą `i` znaki porównujemy bez
   rozróżniania wielkości liter, tą samą funkcją wariantów co klasy znaków (`internal/unitab`). Grupa w pętli
   zachowuje wartość z ostatniej iteracji, w której brała udział, tak jak w wynikach `FindAll`.
6. **Budżet kroków.** Krok to wykonanie jednej instrukcji; porównanie odwołania kosztuje tyle kroków, ile ma
   znaków. Budżet dotyczy jednego wywołania (`MatchString`, `FindAll`), łącznie ze wszystkimi pozycjami startu
   i wszystkimi kolejnymi dopasowaniami. Wartość domyślna toru z nawrotami: **16 777 216 kroków** (2²⁴),
   do potwierdzenia pomiarem po napisaniu toru (cel: najgorszy przypadek poniżej sekundy na Macu właściciela,
   tak jak `MaxStates` w ADR 0003). Wywołujący zmienia go przez `Limits.MaxSteps`; wartość ujemna to brak budżetu
   i świadoma rezygnacja z gwarancji.
7. **Limit pamięci.** Stos nawrotów ma limit wpisów (domyślnie 1 048 576); jego przekroczenie daje ten sam błąd
   `budget`. Bez tego budżet kroków ograniczałby czas, ale nie pamięć.
8. **Bez zapamiętywania stanów i bez optymalizacji w v0.1.0.** Tor z nawrotami jest prosty i poprawny; przyspieszenia
   (zapamiętywanie odwiedzonych stanów tam, gdzie odwołanie na to pozwala, prefiksy literalne) to temat po pomiarze
   w etapie 5.
9. **`MatchesEmpty`** dla wyrażenia z odwołaniami liczy się przy kompilacji pod tym samym budżetem; gdyby go
   wyczerpało, błąd zwraca `MatchesEmpty`, a nie kompilacja.

## Jak to sprawdzamy

- 18 przypadków QT3 z listy znanych porażek przechodzi, lista jest pusta, wymaganie XP-005 przechodzi do przyjętych;
- **zgodność torów**: istniejący generator losowych drzew (bez odwołań) uruchamia oba tory na tym samym programie
  i porównuje pozycje całości i grup; to samo w `FuzzMatch`;
- **wyrocznia dla odwołań**: pakiet `regexp` ich nie ma, więc w testach powstaje mały interpreter wzorcowy,
  napisany wprost z definicji na drzewie wyrażenia (wykładniczy, tylko dla krótkich napisów), niezależny od
  programu i obu torów; losowe drzewa z odwołaniami porównujemy z nim;
- **budżet**: wzorce złośliwe (`(a*)*\1b`, `(a|aa)+\1c` na długich napisach) dają `budget` w przewidzianej
  liczbie kroków; test liczy kroki, nie czas;
- fuzzery `FuzzMatch` i `FuzzCompileMatch` obejmują odwołania; kampania przez `fuzzboard` po commicie.

## Konsekwencje

- wyrażenie z odwołaniem może dać `budget` na napisie, na którym odpowiedź istnieje; README mówi to wprost;
- wyrażenie bez odwołań nigdy nie trafia do toru z nawrotami, więc jego gwarancja liniowa się nie zmienia;
- `FindAll` na długim napisie z wyrażeniem z odwołaniem zużywa jeden budżet na całość, więc odbiorca
  (`fn:replace`, `fn:tokenize` w goxpath3go) może potrzebować wyższego budżetu niż `fn:matches`.

## Do decyzji

1. Budżet domyślny 2²⁴ kroków na wywołanie (wartość ostateczna po pomiarze), czy wolisz budżet zależny od
   długości napisu?
2. Jeden budżet na całe wywołanie `FindAll` (twarda granica czasu wywołania), czy osobny na każde kolejne
   dopasowanie (mniej fałszywych odmów, ale czas rośnie z liczbą dopasowań)? Proponuję pierwsze.

## Uzupełnienie po implementacji (2026-12-14)

Test zgodności torów (pkt „Jak to sprawdzamy”) znalazł w torze bez nawrotów z etapu 1 rzadkie odstępstwa od reguł
pustych powtórzeń z ADR 0002, np. `(?:(?:é)*?)*` na `éé` dawało dwa dopasowania po jednym znaku zamiast jednego,
a `(?:^|a)+` na `a` dopasowanie puste. Przyczyna: pętle `*` i `+` bez licznika przerywały puste powtórzenia przez
usuwanie powtórzonych stanów, co jest regułą „ścieżka nie odwiedza stanu dwa razy na tej samej pozycji”, a nie
regułą „powtórzenie nieobowiązkowe, które niczego nie zużyło, odpada”. Zmiany, które z tego wynikły:

1. **Pkt 3 dotyczy obu torów.** Każda pętla, której ciało może dopasować napis pusty (także `*` i `+`), jest pętlą
   z licznikiem w każdym programie, nie tylko w programie z odwołaniami. Program dla obu torów jest ten sam.
2. **Stan wątku w torze bez nawrotów** dostał jedną liczbę: poziom najbardziej zewnętrznej pętli, której bieżące
   powtórzenie niczego jeszcze nie zużyło. Dzięki niej dwa wątki w tym samym stanie mają naprawdę tę samą
   przyszłość. Koszt programu (`Cost`, ADR 0002) rośnie o mnożnik „liczba zagnieżdżonych pętli z licznikiem + 1”;
   gwarancja liniowa zostaje.
3. **Zagnieżdżenie pętli z licznikiem w torze bez nawrotów: najwyżej 8** (było 4), bo liczą się teraz także
   pętle `*` i `+` o pustym ciele; dziewięć takich pętli jedna w drugiej daje `too-large`. W torze z nawrotami
   granicą jest 255.
4. **Cena**: pętle o pustym ciele idą w torze bez nawrotów wolniejszą drogą (stany z licznikami). Pomiar
   z 2026-12-14 (MacBook Air M4, milion znaków, brak dopasowania): `^a*b` 0,03 s, `^(a|aa)*b` 0,06 s,
   `^(a*)*b` 0,26 s, `^((a*)+)+b` 1,45 s. Stanu sprzed zmiany nie zmierzono. Temat na etap 5.
5. **Budżet 2²⁴ kroków** wyczerpuje się na tym samym sprzęcie po około 0,05 s (`(a|aa)+\1b`, `(a*)*\1b`),
   a nie po sekundzie, którą dopuszczał pkt 6. Wartość zostaje, jak przyjęto; podniesienie jej (2²⁷ to około
   0,4 s) jest tanie i może być osobną decyzją, gdy odbiorcy pokażą fałszywe odmowy (właściciel, 2026-12-14: „możesz
   zostawić na razie jak jest”).

Wynik: 1 002 z 1 002 przypadków `fn/matches.re.xml`; tory zgadzają się ze sobą i z interpreterem wzorcowym na
czterech zarodkach po 150 000 drzew (bez odwołań i z odwołaniami).

## Uzupełnienie po podłączeniu w goxpath3go (2026-12-14)

Sesja goxpath3go podłączyła silnik jako wariant i zgłosiła dwie rzeczy dotyczące budżetu:

6. **Budżet na wywołanie i liczba kroków.** Odbiorca ma własny budżet obliczenia i musi móc przerwać długie
   dopasowanie także w torze bez nawrotów (zmierzył 16,4 s dla `(a?){500}a{500}b` na 100 000 znaków, w granicach
   limitu stanów). Doszły `Regexp.MatchStringSteps` i `Regexp.FindAllSteps`: budżet kroków podany na to jedno
   wywołanie i liczba wykonanych kroków w wyniku, także przy błędzie. Liczba kroków zależy tylko od wyrażenia,
   napisu i wersji biblioteki. Dopasowania z `context.Context` nie dodajemy: przerwanie zależne od zegara
   dawałoby wynik zależny od maszyny.
7. **Koszt porównania odwołania** (zmiana pkt 6 decyzji). Porównanie bez flagi `i` jest porównaniem bajtów,
   dużo tańszym niż krok programu, a liczone po kroku na znak wyczerpywało budżet na zwykłym wyrażeniu
   (`^(\w+)\1x` na 40 kB: błąd po 3 ms). Teraz: porównanie, które odpada na długości albo na pierwszym bajcie,
   nie kosztuje nic ponad krok instrukcji; pozostałe kosztuje krok na każde zaczęte 16 bajtów. Z flagą `i` nadal
   krok na znak. Ten sam przypadek mieści się teraz w budżecie domyślnym.
