# Wymagania: bezpieczeństwo

Przegląd szkiców w etapie 1 i 2 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Dla wyrażenia bez odwołań wstecznych liczba kroków dopasowania nie przekracza (długość napisu + 1) × koszt programu, niezależnie od wzorca; test na wzorcach złośliwych pokazuje wzrost liniowy. Test liczy kroki, nie czas zegarowy. Przy szukaniu z pozycjami w programie jednoznacznym granicą jest (długość napisu + 1) × (koszt programu + 3) + 64 (ADR 0008). `FindAll` z przebiegiem wstecz (ADR 0010, 0011) dokłada najwyżej (długość napisu + 1) × 2 × koszt programu. |
| SAFE-002 | Na jednej pozycji napisu jest odwiedzanych najwyżej tyle stanów, ile wynosi koszt programu; pamięć dopasowania zależy od tej liczby i liczby grup, nie od długości napisu. |
| SAFE-005 | Limity zagnieżdżenia drzewa i rozmiaru programu są sprawdzane przed alokacją programu; przekroczenie daje błąd ze stałym kodem. Zero oznacza wartość domyślną, wartość ujemna brak limitu. |
| SAFE-006 | Kompilacja ma czas i pamięć ograniczone przez limity, także dla liczników zagnieżdżonych: rozmiar po skopiowaniu jest liczony arytmetycznie, bez kopiowania. |
| SAFE-009 | Limit stanów na jednej pozycji napisu działa tylko dla programu, którego koszt go przekracza; jego przekroczenie i przekroczenie budżetu kroków dają błąd ze stałym kodem, nigdy wynik „nie pasuje” ani zawieszenie. |
| SAFE-004 | Limity dopasowania podaje wywołujący: liczba stanów na jednej pozycji napisu i łączna liczba kroków jednego wywołania; zero to wartość domyślna, wartość ujemna to brak limitu. |
| SAFE-007 | Żadne wejście (wzorzec, flagi, napis) nie powoduje paniki; parser, dopasowanie rdzenia i publiczne API mają fuzzery. |
| SAFE-010 | Limit długości wzorca i zagnieżdżenia grup sprawdza parser odmiany: długość przed budową drzewa, zagnieżdżenie w jej trakcie; przekroczenie daje błąd ze stałym kodem. |
| SAFE-003 | Wyrażenie z odwołaniem wstecznym jest wykonywane torem z nawrotami pod budżetem kroków jednego wywołania (dla `FindAll`: wszystkich dopasowań razem) i limitem pamięci stosu nawrotów; wyczerpanie daje błąd ze stałym kodem, nigdy wynik „nie pasuje” (ADR 0004). |
| SAFE-008 | Wywołujący może odczytać, którym torem wykonuje się wyrażenie. |
| SAFE-012 | `FindAll` dla wyrażenia bez liczników w stanie wątku i bez odwołań wstecznych, na napisie do 1 MiB, ma liczbę kroków liniową w długości napisu, także gdy gałąź o wyższym pierwszeństwie czyta daleko i przegrywa (`a.*b\|a` na „aaa…”): najwyżej 3 × (długość napisu + 1) × koszt programu (ADR 0011). |
| SAFE-011 | Pytanie „czy pasuje” dla wyrażenia z dużym licznikiem o przedziale (`x{n,m}`, m większe od n) albo o ciele jednoznakowym nie mnoży stanów przez wartości licznika: liczba kroków rośnie liniowo z długością napisu, bez błędu `budget` (ADR 0006). |

Status: szkic

| Id | Wymaganie |
|---|---|
