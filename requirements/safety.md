# Wymagania: bezpieczeństwo

Przegląd szkiców w etapie 1 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Dla wyrażenia bez odwołań wstecznych liczba kroków dopasowania nie przekracza (długość napisu + 1) × koszt programu, niezależnie od wzorca; test na wzorcach złośliwych pokazuje wzrost liniowy. Test liczy kroki, nie czas zegarowy. |
| SAFE-002 | Na jednej pozycji napisu jest odwiedzanych najwyżej tyle stanów, ile wynosi koszt programu; pamięć dopasowania zależy od tej liczby i liczby grup, nie od długości napisu. |
| SAFE-005 | Limity zagnieżdżenia drzewa i rozmiaru programu są sprawdzane przed alokacją programu; przekroczenie daje błąd ze stałym kodem. Zero oznacza wartość domyślną, wartość ujemna brak limitu. |
| SAFE-006 | Kompilacja ma czas i pamięć ograniczone przez limity, także dla liczników zagnieżdżonych: rozmiar po skopiowaniu jest liczony arytmetycznie, bez kopiowania. |
| SAFE-009 | Limit stanów na jednej pozycji napisu działa tylko dla programu, którego koszt go przekracza; jego przekroczenie i przekroczenie budżetu kroków dają błąd ze stałym kodem, nigdy wynik „nie pasuje” ani zawieszenie. |

Status: szkic

| Id | Wymaganie |
|---|---|
| SAFE-003 | Wyrażenie z odwołaniem wstecznym jest wykonywane z budżetem kroków; wyczerpanie budżetu daje błąd ze stałym kodem, nigdy wynik „nie pasuje”. |
| SAFE-004 | Budżet podaje wywołujący: zero to wartość domyślna, wartość ujemna to brak budżetu. |
| SAFE-007 | Żadne wejście (wzorzec, flagi, napis) nie powoduje paniki; parser, kompilacja i dopasowanie mają fuzzery. |
| SAFE-008 | Wywołujący może odczytać, którym torem wykonuje się wyrażenie. |
| SAFE-010 | Limit długości wzorca jest sprawdzany przez parser odmiany przed budową drzewa. |
