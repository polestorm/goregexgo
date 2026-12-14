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
| 6 | `regexp` z Go na pewno. **Otwarte**: pozostali kandydaci i publiczny wsad, do ustalenia przed etapem 5 | pkt 14 |
| 7 | pakiet `regex` | pkt 2 |

## Nowe pytania

8. **Liczniki bez kopiowania** (ADR 0001, pkt 8): rozstrzygnięte, ADR 0002 przyjęty przez właściciela
   2026-12-14, razem z kontraktem „koszt ponad limit stanów może dać błąd `budget` przy dopasowaniu, a nie
   przy kompilacji”.
9. **Wartości domyślne limitów i budżetu kroków** (ADR 0001, pkt 6 i 7): dziś tymczasowe (`MaxStates` i
   `MaxProgram` 262 144, `MaxNesting` 1000, `ExpandLimit` 64, zagnieżdżenie liczników 4). Do zmierzenia na
   prawdziwych wzorcach (QT3, zestaw XSD) w etapie 2 i zapisania w osobnym ADR.
11. **GitHub Actions nie startuje** (2026-12-14): pierwszy przebieg CI na `df45f2f` nie ruszył, bo konto ma
    nieudaną płatność albo limit wydatków („recent account payments have failed or your spending limit needs
    to be increased”). Do załatwienia przez właściciela w ustawieniach rozliczeń; kod nie jest przyczyną.
10. **XSD 1.1** (dodatek G): osobny etap po v0.1.0 czy w v0.1.0, jeśli różnice okażą się drobne? Do sprawdzenia
    z tekstem rekomendacji w etapie 2.
