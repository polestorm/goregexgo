# Wymagania: rdzeń

Przegląd szkiców w etapie 1 (2026-12-14). Źródło semantyki: F&O 3.1, rozdz. 5.6.1–5.6.6 (pierwsza alternatywa
wygrywa: 5.6.4; ostatnie dopasowanie grupy i zachowanie zależne od implementacji przy pustych powtórzeniach:
5.6.1.3; kotwice wielowierszowe: 5.6.2).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CORE-001 | Drzewo wyrażenia nie zna pojęć odmian: znak ze zbioru przedziałów, konkatenacja, alternatywa, licznik zachłanny i leniwy, grupa przechwytująca, kotwice, odwołanie wsteczne. Drzewo, które nie spełnia warunków rdzenia, daje błąd ze stałym kodem, nie panikę. |
| CORE-002 | Wygrywa dopasowanie zaczynające się najwcześniej, a wśród nich to o najwyższym pierwszeństwie: pierwsza alternatywa, licznik zachłanny woli kolejne powtórzenie, leniwy wyjście. |
| CORE-004 | Grupa w liczniku podaje pozycje z ostatniego powtórzenia, w którym brała udział; grupa, która nie brała udziału, ma pozycje −1. |
| CORE-005 | Kolejne dopasowania nie nakładają się; dopasowanie puste, które styka się z końcem poprzedniego dopasowania, jest pomijane, a szukanie rusza o jeden znak dalej. |
| CORE-006 | Dopasowanie całego napisu nie wymaga kotwic w drzewie i wybiera ścieżkę o najwyższym pierwszeństwie spośród tych, które kończą się na końcu napisu. |
| CORE-007 | Liczniki `{n}`, `{n,}`, `{n,m}` działają dla każdego n i m do 2 147 483 647; rozmiar programu nie zależy od wartości dużego licznika (ADR 0002). |
| CORE-008 | Kotwice: początek i koniec napisu; początek wiersza na początku napisu i po każdym #xA, który nie jest ostatnim znakiem napisu; koniec wiersza na końcu napisu i przed każdym #xA. |
| CORE-011 | Na wspólnym podzbiorze składni wynik zgadza się z pakietem `regexp` z Go; każda różnica jest opisana w `docs/differences.md`. |
| CORE-012 | Licznik skompilowany przez kopiowanie ciała i ten sam licznik jako pętla z licznikiem dają te same dopasowania i pozycje grup. |
| CORE-013 | Pętla, której ciało pasuje do napisu pustego, kończy się: nieobowiązkowe powtórzenie puste nie jest wykonywane, obowiązkowe może być puste (ADR 0002). |
| CORE-010 | Biblioteka podaje liczbę grup, grupę nadrzędną każdej grupy i odpowiedź, czy wyrażenie pasuje do napisu pustego. |
| CORE-003 | Oba tory wykonania dają dla wyrażenia bez odwołań wstecznych te same pozycje całości i grup. |
| CORE-009 | Odwołanie wsteczne pasuje do tego samego ciągu znaków, który ostatnio dopasowała grupa; z flagą `i` bez rozróżniania wielkości liter; grupa, która nie brała udziału, daje napis pusty (F&O 5.6.1.4). |
| CORE-014 | Odpowiedź „czy pasuje” (bez pozycji) liczona automatem z tablicą przejść jest taka sama jak odpowiedź toru bez nawrotów z pozycjami: dla szukania i dla całego napisu, z kotwicami, z licznikami w stanie automatu i przy stale opróżnianych tablicach. |
| CORE-015 | Znak albo ciąg sąsiednich znaków (napis wymagany, ADR 0007), który występuje w każdym dopasowaniu, jest wyznaczany przy kompilacji; szukanie w napisie bez niego odpowiada „brak dopasowania” bez uruchamiania toru, tak samo jak odpowiedziałby tor, i liczy krok za każdy bajt napisu. |
| CORE-016 | Odpowiedź „czy pasuje” liczona torem bez nawrotów z usuwaniem wątków zdominowanych i ze zbiorami liczników jest taka sama jak odpowiedź z pozycjami; wątek zdominowany przez wątek o wyższym pierwszeństwie nie zmienia też pozycji dopasowania (ADR 0006). |
| CORE-017 | Program jednoznaczny (po każdym znaku najwyżej jedna instrukcja przyjmuje następny znak) szuka z pozycjami jednym wątkiem po tablicy, także z kotwicami; dopasowania i pozycje grup są te same co z list wątków, a praca nieudanych prób jest ograniczona, więc czas zostaje liniowy (ADR 0008). |

Status: szkic

| Id | Wymaganie |
|---|---|
