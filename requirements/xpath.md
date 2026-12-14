# Wymagania: odmiana XPath 3.1

Źródło: XPath and XQuery Functions and Operators 3.1 (Rekomendacja W3C z 21 marca 2017), rozdz. 5.6.1 (składnia)
i 5.6.2 (flagi); składnia bazowa: XML Schema Part 2: Datatypes Second Edition, dodatek F.

Przegląd szkiców w etapie 2 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| XP-001 | Składnia według F&O 5.6.1: składnia XSD rozszerzona o kotwice `^` i `$`, liczniki leniwe, grupy przechwytujące i nieprzechwytujące `(?:…)`, odwołania wsteczne i ucieczkę `\$`. Parser daje drzewo rdzenia; dopasowanie może zacząć się w dowolnym miejscu napisu. |
| XP-002 | Flagi `s`, `m`, `i`, `x`, `q` według F&O 5.6.2; nieznana litera flagi jest zgłaszana wywołującemu (`err:FORX0001`). Z flagą `i` warianty wielkości liter dostają znaki i przedziały, a ucieczki klas (`\p{Lu}`) nie. |
| XP-003 | Wzorzec niepoprawny daje błąd z kodem `syntax` i pozycją we wzorcu; odbiorca przekłada go na `err:FORX0002`. |
| XP-004 | Odwołanie wsteczne do grupy, która nie istnieje albo nie jest jeszcze zamknięta, to błąd składni; kolejne cyfry należą do odwołania, dopóki istnieje grupa o takim numerze. |
| XP-006 | Przypadki `fn/matches.re.xml` z QT3, które dotyczą XPath 3.1 z XSD 1.1, dają oczekiwany wynik na poziomie silnika poza listą `testdata/qt3-matches-re.known`; test pilnuje listy w obie strony (przypadek z listy, który zaczął przechodzić, też jest błędem). |

Status: szkic

| Id | Wymaganie |
|---|---|
| XP-005 | Wszystkie przypadki `fn/matches.re.xml` z QT3, które dotyczą XPath 3.1 z XSD 1.1 (1 002 z 1 009 w przypiętym commicie), dają oczekiwany wynik na poziomie silnika: lista znanych porażek jest pusta. Wymaga odwołań wstecznych (etap 3). |
