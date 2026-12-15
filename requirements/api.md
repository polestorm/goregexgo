# Wymagania: repozytorium, API i zgodność

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie ma test, który się do niego odwołuje, a każde odwołanie `REQ:` wskazuje istniejące wymaganie. |
| API-002 | Kod biblioteki (wszystko poza testami i `tools/`) importuje tylko bibliotekę standardową Go i własne pakiety; nie importuje `regexp` ani `regexp/syntax` i nie używa cgo. |
| API-003 | Moduł główny nie ma sekcji `require`; każdy `go.mod` w repozytorium ma `go 1.26`. |
| API-004 | W katalogu głównym leżą tylko `LICENSE`, `NOTICE`, `README.md` i `go.mod` (pliki ukryte i katalogi się nie liczą). |
| API-009 | Wejście to `string`; pozycje dopasowań są w bajtach, jako pary indeksów dla całości i każdej grupy, −1 dla grupy, która nie brała udziału. |
| API-010 | Wyrażenie skompilowane jest niezmienne i bezpieczne do równoczesnego użycia z wielu gorutyn. |
| API-005 | Publiczne API pakietu `regex` jest zapisane we wzorcu `api/regex.txt`; test porównuje wzorzec z kodem. |
| API-006 | Błąd biblioteki to `*regex.Error` ze stałym kodem i pozycją we wzorcu; kody są w `docs/errors.md`, test sprawdza zgodność katalogu z kodem i to, że każdy kod poza `internal` (usterka biblioteki, bez wejścia, które ją daje) ma wejście, które go wywołuje. Kod raz wydany nie zmienia znaczenia. |
| API-007 | Komunikaty błędów są po angielsku (drukowalne ASCII) i nie są częścią kontraktu: ten sam kod może mieć różne komunikaty. |
| API-008 | Każdy eksportowany identyfikator ma komentarz dokumentacyjny po angielsku; pakiet ma `Example*` dla głównej drogi użycia każdej odmiany. Test sprawdza obecność komentarzy; ich język sprawdza przegląd. |

Wymagania API-005 do API-008 przyjęte w przeglądzie szkiców przed wydaniem (2026-12-15), z testami w
`regex/api_test.go`.
