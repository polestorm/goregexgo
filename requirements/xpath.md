# Wymagania: odmiana XPath 3.1

Źródło: XPath and XQuery Functions and Operators 3.1, rozdz. 5.6.1 (składnia) i 5.6.2 (flagi).

Status: szkic

| Id | Wymaganie |
|---|---|
| XP-001 | Składnia według F&O 5.6.1: składnia XSD rozszerzona o kotwice `^` i `$`, liczniki leniwe, grupy nieprzechwytujące `(?:…)` i odwołania wsteczne. |
| XP-002 | Flagi `s`, `m`, `i`, `x`, `q` według F&O 5.6.2; nieznana flaga to błąd. |
| XP-003 | Wzorzec niepoprawny daje błąd z kodem, który odbiorca przekłada na `err:FORX0002`. |
| XP-004 | Odwołanie wsteczne do grupy, która nie istnieje albo nie jest jeszcze zamknięta, to błąd składni. |
| XP-005 | Wszystkie przypadki `fn/matches.re.xml` z QT3 (1 012) dają oczekiwany wynik na poziomie silnika. |
