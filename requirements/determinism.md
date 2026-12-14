# Wymagania: powtarzalność

Status: szkic

| Id | Wymaganie |
|---|---|
| DET-001 | To samo wyrażenie, flagi i napis dają ten sam wynik w obrębie wersji biblioteki i wersji Unicode, niezależnie od systemu i architektury. |
| DET-002 | Tablice Unicode są dostępne wyłącznie przez `internal/unitab`; biblioteka podaje wersję Unicode, z którą została zbudowana. |
| DET-003 | Wynik nie zależy od kolejności iteracji po mapach ani od liczby gorutyn. |
