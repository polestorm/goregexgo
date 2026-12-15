# Wymagania: powtarzalność

Przegląd szkiców w etapie 2 (2026-12-14).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DET-002 | Tablice Unicode są dostępne wyłącznie przez `internal/unitab` (żaden inny pakiet biblioteki nie importuje `unicode`); biblioteka podaje wersję Unicode, z którą została zbudowana. |
| DET-004 | Liczba kroków wywołania zależy tylko od wyrażenia, napisu i rodzaju wywołania: nie od tego, co ta sama maszyna liczyła wcześniej, ani od rozmiaru jej tablic. |
| DET-001 | To samo wyrażenie, flagi i napis dają ten sam wynik (odpowiedź, pozycje, liczba kroków, kod błędu) w obrębie wersji biblioteki i wersji Unicode, niezależnie od systemu i architektury. Test porównuje skrót wyników stałego zestawu z wartością zapisaną dla wersji Unicode; ten sam test biegnie na każdym systemie CI. |
| DET-003 | Wynik nie zależy od kolejności iteracji po mapach ani od liczby gorutyn: skrót tego samego zestawu liczony przez 1, 2 i 8 gorutyn, dwukrotnie, jest ten sam. |

DET-001 i DET-003 przyjęte w przeglądzie szkiców przed wydaniem (2026-12-15), z testami w `regex/api_test.go`.
Skrót sprawdzony 2026-12-15 na darwin/arm64, linux/arm64, linux/amd64 i linux/386 (Go 1.26.6, Unicode 15.0.0).
