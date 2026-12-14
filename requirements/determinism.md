# Wymagania: powtarzalność

Przegląd szkiców w etapie 2 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DET-002 | Tablice Unicode są dostępne wyłącznie przez `internal/unitab` (żaden inny pakiet biblioteki nie importuje `unicode`); biblioteka podaje wersję Unicode, z którą została zbudowana. |
| DET-004 | Liczba kroków wywołania zależy tylko od wyrażenia, napisu i rodzaju wywołania: nie od tego, co ta sama maszyna liczyła wcześniej, ani od rozmiaru jej tablic. |

Status: szkic

| Id | Wymaganie |
|---|---|
| DET-001 | To samo wyrażenie, flagi i napis dają ten sam wynik w obrębie wersji biblioteki i wersji Unicode, niezależnie od systemu i architektury. |
| DET-003 | Wynik nie zależy od kolejności iteracji po mapach ani od liczby gorutyn. |
