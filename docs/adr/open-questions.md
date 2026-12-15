# Pytania otwarte — goregexgo

Spisane 2026-12-14 przy zakładaniu katalogu (sesja goxpath3go). Każde do decyzji właściciela; odpowiedź
dopisujemy z datą, decyzję przenosimy do ADR.

1. **Silnik dla odwołań wstecznych**: jeden silnik z nawrotami i budżetem kroków dla wszystkich wyrażeń, czy dwa
   tory (bez nawrotów dla wyrażeń bez odwołań, z nawrotami i budżetem tylko dla wyrażeń z odwołaniami)?
   Propozycja sesji goxpath3go: dwa tory, bo gwarancja liniowa dla zwykłych wyrażeń jest dziś faktem i nie
   powinna zniknąć.
2. **Odmiana zgodna z RE2 albo Perlem** dla projektów, które dziś używają `regexp` do własnych wzorców
   (gomermaidgo, gopdfgo, gosettingsgo i inne): w zakresie v0.1.0, później, czy wcale?
3. **Unicode**: na start pakiet `unicode` z Go za warstwą wewnętrzną (wynik zależy od wersji Go), czy od razu
   własne tablice? `gounicodego` nie jest jeszcze założone (`../goxpath3go/docs/adr/open-questions.md` pkt 12 i 13).
4. **Kształt API**: napisy czy także `[]byte` i strumień; pozycje w bajtach czy w znakach; czy zamiana
   i dzielenie należą do biblioteki, czy do odbiorców.
5. **Literatura a czysty rodowód**: czy artykuły opisujące konkretne implementacje (np. seria o RE2) wolno czytać
   jako literaturę, skoro kodu tych implementacji nie czytamy?
6. **Tabela porównania w README**: z kim się porównujemy (`regexp` z Go na pewno; inne silniki w Go do ustalenia)
   i na jakim publicznym wsadzie.
7. **Nazwa pakietu**: `regex` (kolizja nazwy z niczym w bibliotece standardowej, ale blisko `regexp`) czy inna.

## Odpowiedzi

2026-12-14: właściciel przyjął ADR 0001 („przyjmuję ADR 0001, zacznij etap 0”), a z nim rekomendacje zapisane
w jego punktach:

| Pytanie | Rozstrzygnięcie | ADR 0001 |
|---|---|---|
| 1 | dwa tory: bez nawrotów dla wyrażeń bez odwołań, nawracanie z budżetem kroków dla wyrażeń z odwołaniami | pkt 5 i 6 |
| 2 | odmiana RE2 albo Perla nie w v0.1.0; rdzeń ma jej nie wykluczać. **Otwarte**: czy i kiedy po v0.1.0 | pkt 3 |
| 3 | na start pakiet `unicode` z Go za `internal/unitab`, własne tablice z `gounicodego` później | pkt 10 |
| 4 | napisy, pozycje w bajtach; zamiana i dzielenie u odbiorców; `[]byte` i strumień poza v0.1.0 | pkt 9 |
| 5 | publikacje naukowe tak; artykuły z kodem konkretnej implementacji (np. seria o RE2) nie | pkt 13 |
| 6 | `regexp` z Go na pewno. Rozstrzygnięte 2026-12-14 (ADR 0005): wsad generuje `tools/bench` z ustalonego zarodka; pozostali kandydaci to `grafana/regexp`, `coregex`, `go-re2` i `regexp2` (właściciel: „możesz też sprawdzić inne biblioteki, jeżeli istnieją”) | pkt 14 |
| 7 | pakiet `regex` | pkt 2 |

## Nowe pytania

8. **Liczniki bez kopiowania** (ADR 0001, pkt 8): rozstrzygnięte, ADR 0002 przyjęty przez właściciela
   2026-12-14, razem z kontraktem „koszt ponad limit stanów może dać błąd `budget` przy dopasowaniu, a nie
   przy kompilacji”.
9. **Wartości domyślne limitów i budżetu kroków** (ADR 0001, pkt 6 i 7): rozstrzygnięte, [ADR 0003](0003-limits.md)
   przyjęty przez właściciela 2026-12-14 (`MaxStates` 16 384).
11. **GitHub Actions nie startuje** (2026-12-14): pierwszy przebieg CI na `df45f2f` nie ruszył, bo konto ma
    nieudaną płatność albo limit wydatków („recent account payments have failed or your spending limit needs
    to be increased”). Kod nie jest przyczyną. Decyzja właściciela z 2026-12-14: darmowe minuty są wyczerpane, **CI jest wstrzymane** (`gh workflow disable test.yml`, plik workflow zostaje bez zmian); sprawdzimy je przy upublicznieniu repozytorium (`gh workflow enable test.yml`). Do tego czasu testy biegną lokalnie, a workflow jest niesprawdzony na Linuksie i Windowsie.
10. **XSD 1.1** (dodatek G): osobny etap po v0.1.0 czy w v0.1.0, jeśli różnice okażą się drobne? Do sprawdzenia
    z tekstem rekomendacji w etapie 2.
12. **Liczba przypadków `fn/matches.re.xml`**: rozstrzygnięte 2026-12-14 (właściciel: „Zgoda”). Brief i ADR 0001
    mówiły o 1 012 przypadkach; w przypiętym commicie QT3 plik ma 1 009 (trzy dalsze, `re00369`, `re00461`,
    `re00981`, są w komentarzach XML), z czego do XPath 3.1 z XSD 1.1 stosują się 1 002 (trzy wymagają XSD 1.0,
    cztery są tylko dla XQuery). Kryterium 1 brzmi „1 002 z 1 002”.
13. **Dopasowanie do `(?:…)` w odmianie XSD** (2026-12-14): odmiana XSD 1.0 odrzuca `(?:a)`, liczniki leniwe
    i `\$` zgodnie z dodatkiem F. Jeśli goxsdgo ma dziś inaczej dla jakiegoś przypadku z zestawu W3C, wyjdzie
    to w etapie 4.

2026-12-15, pytanie 11: repozytorium jest publiczne od 2026-12-15 (właściciel: „możesz upublicznić repo, zrobić
CI”), workflow `test` włączony tego samego dnia; wynik pierwszego przebiegu w `docs/testing.md`.
