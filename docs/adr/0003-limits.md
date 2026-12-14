# ADR 0003: wartości domyślne limitów

Status: **przyjęta** · 2026-12-14 (właściciel: „Zgoda” na propozycję z `MaxStates` 16 384; pytanie 9 w `open-questions.md`)

## Kontekst

ADR 0001 (pkt 6 i 7) i ADR 0002 wprowadziły limity, ale ich wartości były tymczasowe. Etap 2 dał parsery
i publiczne API, więc wartości można było zmierzyć na całej drodze od wzorca do wyniku.

## Pomiar (2026-12-14, drzewo robocze etapu 2 na `f60c400`)

MacBook Air M4, Go 1.26.6, darwin/arm64, jeden wątek; `GOREGEXGO_MEASURE=1 go test ./regex -run
TestMeasureStateLimit -v`, najlepszy z 3 przebiegów. Wyrażenie `(a|aa){1,2000000}b` na napisie z 600 000 liter
`a` ma po n znakach około n stanów, więc pracuje, dopóki nie zadziała limit stanów na pozycję:

| `MaxStates` | Czas do błędu `budget` |
|---|---|
| 4 096 | 0,08 s |
| 8 192 | 0,32 s |
| 16 384 | 1,33 s |
| 32 768 | 5,46 s |
| 65 536 | 22,3 s |

Czas rośnie z kwadratem limitu (praca to około L²/2 kroków). Dla porównania wyrażenie bez liczników `(a|aa)*b`
na 2 000 000 znaków kończy się w 0,12 s. Dotychczasowa wartość tymczasowa 262 144 oznaczałaby kilka minut pracy
jednego wywołania, zanim silnik odmówi.

Zestaw `fn/matches.re.xml` (1 002 przypadki dotyczące XPath 3.1) i testy przeniesione z goxsdgo, w tym wyrażenia
z licznikami do 2 147 483 647, mieszczą się w wartościach poniżej: żaden nie dostaje błędu limitu.

## Decyzja

| Limit | Wartość domyślna | Gdzie | Uzasadnienie |
|---|---|---|---|
| długość wzorca | 1 048 576 bajtów | parser | wzorce w schematach i zapytaniach mają do kilku tysięcy znaków; limit chroni tylko przed wejściem wielkości megabajtów |
| zagnieżdżenie grup | 1 000 (zmiana z 2026-12-14, niżej; wcześniej 500) | parser | parser jest rekurencyjny, więc głębokość musi być ograniczona; prawdziwe wzorce mają kilka poziomów |
| zagnieżdżenie drzewa | 4 096 (wcześniej 1 000) | kompilator | drzewo ma najwyżej cztery węzły na poziom grupy (grupa, alternatywa, konkatenacja, kwantyfikator); wcześniejszy opis „dwa węzły” był błędny i grupa z alternatywą i kwantyfikatorem trafiała w limit już przy ok. 250 poziomach |
| rozmiar programu | 262 144 instrukcji | kompilator | liczniki ponad próg kopiowania nie powiększają programu, więc taki rozmiar daje dopiero wzorzec wielkości setek kilobajtów |
| próg kopiowania licznika (`ExpandLimit`) | 2 048 instrukcji (ADR 0005; wcześniej 64) | kompilator | ADR 0002, ADR 0005 |
| zagnieżdżenie liczników w stanie wątku | 8 (od ADR 0004; wcześniej 4) | kompilator | stała, nie limit do ustawienia (ADR 0002) |
| kroki wywołania w torze z nawrotami | 16 777 216 | dopasowanie | ADR 0004 |
| stany na pozycję (`MaxStates`) | 16 384 | dopasowanie | najgorszy przypadek do błędu około 1,3 s na pomiarze wyżej; wyrażenie bez dużych liczników nigdy go nie osiąga |
| kroki jednego wywołania (`MaxSteps`), tor bez nawrotów | 67 108 864 + 32 na bajt napisu (zmiana z 2026-12-14, niżej; wcześniej bez limitu) | dopasowanie | zwykłe wyrażenie (do 32 stanów na pozycję) nie wyczerpie go na napisie żadnej długości; wyrażenie z tysiącami stanów na pozycję kończy się po około 2 s |

Wywołujący zmienia `MaxStates` i `MaxSteps` przez `Regexp.WithLimits`. Limity parsera i kompilatora nie mają
jeszcze publicznych ustawień; dojdą, gdy odbiorca (goxpath3go, goxsdgo) pokaże taką potrzebę.

## Znane ograniczenie

Poprawione 2026-12-14 po pomiarze sesji goxsdgo (pierwotny opis mówił o każdym dopasowaniu). Prosty licznik
z dużym maksimum, np. `.{0,65535}b` albo `a{1,65535}b`, daje błąd `budget` wtedy, gdy wyrażenie **szuka
dopasowania w dowolnym miejscu** napisu dłuższego niż limit stanów: każda pozycja startu ma własną wartość
licznika, więc na jednej pozycji napisu żyje tyle stanów, ile znaków wstecz sięga licznik. Zmierzone na 70 000
znaków: błąd po 1,3 s. Nie dotyczy to dopasowania całego napisu (odmiana XSD: `.{0,65535}` na 70 000 znaków
odpowiada w 10 ms) ani wyrażenia XPath zakotwiczonego na początku (`^.{0,65535}b`: 5 ms), bo wtedy start jest
jeden. Odpowiedź dałoby się policzyć tanio także przy szukaniu: ciało jest jednym znakiem, więc zbiór
osiągalnych wartości licznika jest przedziałem i mógłby być jednym stanem. To optymalizacja do rozważenia
w etapie 5; do tego czasu odbiorca, który spodziewa się takich wzorców, podnosi `MaxStates`.

## Rozstrzygnięcia

1. `MaxStates` wynosi 16 384 (przyjęte 2026-12-14).
2. `MaxSteps` nie ma wartości domyślnej dla toru bez nawrotów; budżet kroków dla odwołań wstecznych ustali
   etap 3. Potwierdzone przez właściciela 2026-12-14: „jeśli to bezpieczne i nie zawiesi programu, to może
   zostać”. Program się nie zawiesi: wywołanie wykonuje najwyżej (długość napisu + 1) × `MaxStates` kroków.
   Granica jest jednak wysoka: wyrażenie z dużym licznikiem, które trzyma liczbę stanów tuż pod limitem, na
   napisie z miliona znaków może pracować rzędu minut (szacunek z pomiaru wyżej, około 10⁸ kroków na sekundę;
   niezmierzone wprost). Odbiorca, który przyjmuje obce wzorce i długie napisy, ustawia `MaxSteps`.
3. **Zmiana rozstrzygnięcia 2 (2026-12-14).** Sesja goxpath3go zmierzyła 16,4 s w jednym wywołaniu dla
   `(a?){500}a{500}b` na 100 000 znaków, w granicach limitu stanów. Właściciel: „16 s to za długo czekania”.
   Tor bez nawrotów dostaje domyślny budżet kroków: 2²⁶ (67 108 864) plus 32 na każdy bajt napisu. Część
   zależna od długości sprawia, że wyrażenie o najwyżej 32 stanach na pozycję nie dostanie błędu na napisie
   żadnej długości; stała część to około 2 s na najwolniejszej ścieżce (stany z licznikami, około 35 mln kroków
   na sekundę na Macu właściciela). Ten sam przypadek kończy się teraz błędem `budget` po około 2 s. Wartość
   ujemna `MaxSteps` przywraca brak budżetu.
4. **Zagnieżdżenie grup 1 000 (2026-12-14).** Sesja goxsdgo zgłosiła, że jej dotychczasowy limit to 1 000,
   a nasz 500 czyniłby wariant na goregexgo węższym. Właściciel: „możesz podnieść liczbę nawiasów do 1000”.
   Razem z tym limit zagnieżdżenia drzewa w kompilatorze rośnie z 1 000 do 4 096, bo jeden poziom grupy to do
   czterech węzłów drzewa; inaczej limit grup byłby w praktyce niższy od podanego. Sprawdza to
   `TestNestingLimit`: 1 000 poziomów w trzech kształtach kompiluje się i dopasowuje w kilka milisekund,
   1 001 daje `too-deep`.

