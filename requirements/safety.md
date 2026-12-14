# Wymagania: bezpieczeństwo

Status: szkic

| Id | Wymaganie |
|---|---|
| SAFE-001 | Dla wyrażenia bez odwołań wstecznych czas dopasowania jest O(długość napisu × rozmiar programu) niezależnie od wzorca; test na wzorcach złośliwych pokazuje wzrost liniowy. |
| SAFE-002 | Dla wyrażenia bez odwołań wstecznych pamięć dopasowania zależy od rozmiaru programu i liczby grup, nie od długości napisu. |
| SAFE-003 | Wyrażenie z odwołaniem wstecznym jest wykonywane z budżetem kroków; wyczerpanie budżetu daje błąd ze stałym kodem, nigdy wynik „nie pasuje”. |
| SAFE-004 | Budżet podaje wywołujący: zero to wartość domyślna, wartość ujemna to brak budżetu. |
| SAFE-005 | Limity długości wzorca, zagnieżdżenia grup i rozmiaru programu są sprawdzane przed alokacją pamięci, której pilnują; przekroczenie daje błąd ze stałym kodem. |
| SAFE-006 | Kompilacja ma czas i pamięć ograniczone przez limity, także dla liczników zagnieżdżonych. |
| SAFE-007 | Żadne wejście (wzorzec, flagi, napis) nie powoduje paniki; parser, kompilacja i dopasowanie mają fuzzery. |
| SAFE-008 | Wywołujący może odczytać, którym torem wykonuje się wyrażenie. |
