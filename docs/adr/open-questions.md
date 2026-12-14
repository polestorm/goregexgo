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
