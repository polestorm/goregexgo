# Wymagania: rdzeń

Status: szkic

| Id | Wymaganie |
|---|---|
| CORE-001 | Drzewo wyrażenia nie zna pojęć odmian: znak ze zbioru przedziałów, konkatenacja, alternatywa, licznik zachłanny i leniwy, grupa przechwytująca i nieprzechwytująca, kotwice, odwołanie wsteczne. |
| CORE-002 | Dopasowanie ma semantykę Perla: wygrywa pierwsza alternatywa, licznik zachłanny bierze najwięcej, leniwy najmniej; wynik to dopasowanie zaczynające się najwcześniej. |
| CORE-003 | Oba tory wykonania dają dla wyrażenia bez odwołań wstecznych te same pozycje całości i grup. |
| CORE-004 | Grupa w liczniku podaje pozycje z ostatniego powtórzenia, w którym brała udział. |
| CORE-005 | Kolejne dopasowania nie nakładają się; po dopasowaniu pustym szukanie rusza o jeden znak dalej. |
| CORE-006 | Dopasowanie całego napisu (dla XSD) nie wymaga kotwic we wzorcu. |
| CORE-007 | Liczniki `{n}`, `{n,}`, `{n,m}` działają dla każdego n i m do 2 147 483 647 bez pamięci proporcjonalnej do licznika (sposób: ADR 0002). |
| CORE-008 | Kotwice: początek i koniec napisu; w trybie wielowierszowym początek i koniec wiersza według F&O 5.6.2. |
| CORE-009 | Odwołanie wsteczne pasuje do tego samego ciągu znaków, który ostatnio dopasowała grupa; z flagą `i` bez rozróżniania wielkości liter. |
| CORE-010 | Biblioteka podaje liczbę grup, grupę nadrzędną każdej grupy i odpowiedź, czy wyrażenie pasuje do napisu pustego. |
| CORE-011 | Na wspólnym podzbiorze składni wynik zgadza się z pakietem `regexp` z Go; każda różnica jest opisana w `docs/differences.md`. |
