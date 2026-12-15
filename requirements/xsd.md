# Wymagania: odmiana XSD 1.0

Źródło: XML Schema Part 2: Datatypes Second Edition (Rekomendacja W3C z 28 października 2004), dodatek F; znaki
nazw: Extensible Markup Language (XML) 1.0, Second Edition (dodatek B) i Fifth Edition (produkcje 4 i 4a).

Przegląd szkiców w etapie 2 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| XSD-001 | Składnia według dodatku F: nawiasy grupują i nie przechwytują, `^` i `$` poza klasą są zwykłymi znakami, nie ma liczników leniwych ani odwołań wstecznych; dopasowanie zawsze całego napisu. |
| XSD-002 | Klasy znaków: ucieczki jedno- i wieloznakowe, kategorie i bloki Unicode (bloki według Unicode 3.1, jak w dodatku F), odejmowanie klas; dopełnienia liczone względem znaków XML. Nieznana kategoria albo blok to błąd składni. |
| XSD-003 | `\i` i `\c` według XML 1.0 Second Edition (domyślnie) albo Fifth Edition, do wyboru przez wywołującego; biblioteka mówi, czy wyrażenie od tego wyboru zależy. |

Status: szkic

| Id | Wymaganie |
|---|---|
| XSD-004 | Na zestawie W3C XML Schema używanym przez goxsdgo wynik nie jest gorszy niż wariantu na `regexp` (etap 4). |

XSD-004 zostaje szkicem (2026-12-15): sprawdza je goxsdgo swoim zestawem, a test w tym repozytorium nie ma jak
go wykonać, dopóki goxsdgo nie zależy od silnika. Pomiary sesji goxsdgo (zero różnic w werdyktach) są
w `docs/testing.md`; to kryterium 3 z ADR 0001.
