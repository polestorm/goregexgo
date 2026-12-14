# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich wierszem komentarza `// REQ: PREFIKS-nnn`;
test `TestRequirementsCovered` (`internal/project`) sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `API` | `api.md` | reguły repozytorium, API, kody błędów | 0, 1, 2 | częściowo przyjęte |
| `CORE` | `core.md` | drzewo wyrażenia, program, dopasowanie, grupy, liczniki, kotwice | 1, 3 | przyjęte poza odwołaniami wstecznymi i API |
| `SAFE` | `safety.md` | gwarancja czasu, budżet kroków, limity | 1, 3 | przyjęte poza torem z nawrotami |
| `XP` | `xpath.md` | odmiana XPath 3.1 (F&O 5.6) | 2, 3 | przyjęte poza pełnym wynikiem QT3 |
| `XSD` | `xsd.md` | odmiana XSD 1.0 (Part 2, dodatek F) | 2, 4 | przyjęte poza zestawem W3C |
| `DET` | `determinism.md` | powtarzalność wyniku, wersja Unicode | 2, 5 | częściowo przyjęte |

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic` albo `Status: przyjęte` (dokładnie te słowa, nic więcej w wierszu); wiersz dotyczy
tabel pod nim, do następnego takiego wiersza, więc jeden plik może mieć tabelę przyjętą i tabelę szkiców. Szkice
zapisano w etapie 0 (2026-12-14) z ADR 0001, żeby zamiar był znany. Etap zaczyna się od przeglądu swoich szkiców
**z tekstem specyfikacji w ręku** (numery rozdziałów przy każdym wymaganiu uzupełnia ten przegląd), poprawienia ich
i zmiany statusu. `TestRequirementsCovered` wymaga testu tylko dla wymagań przyjętych, ale odwołanie `REQ:` do
nieistniejącego identyfikatora jest błędem zawsze. Identyfikator raz przyjęty nie zmienia znaczenia; wymaganie
wycofane zostaje w pliku z dopiskiem.
