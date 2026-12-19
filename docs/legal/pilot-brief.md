# Právní podklad k pilotu: jeden správce nemovitostí s existujícími nájmy

> **Stav: návrh, neschváleno právníkem.** Každá odpověď, každé ustanovení a každé číslo v tomto dokumentu je
> návrh sepsaný vývojovým týmem. Nic z toho neposoudil, neschválil, nerozhodl ani nepotvrdil právník. Odkazy
> na právní předpisy jsou naším výkladem a patří k tomu, co má právník ověřit.

Připraveno dne 2026-12-18 jako přírůstek R10 plánu pilotu, pro právníka provozovatele.

Jazyk: tento podklad je česky; soubor `docs/legal-questions.md` je anglicky. Vzor smlouvy v oddílu 4 je
česky, protože má být podepsán podle českého práva. Identifikátory otázek odkazují na
`docs/legal-questions.md`. `[doplnit]` označuje hodnotu, kterou neumíme doplnit, `[ověřit]` tvrzení, které
je nutné před podpisem ověřit.

Terminologie: „správce“ zde znamená dvě různé věci. Zákazníkem pilotu je správce nemovitostí; „controller“
je správce osobních údajů (čl. 4 bod 7 GDPR). Tento podklad píše pro první význam „správce nemovitostí“
a pro druhý „správce údajů“.

## 1. Shrnutí

### 1.1 Pilot

Jeden správce nemovitostí přináší asi 60 nájmů bytů, které byly podepsány na papíře. Správce nemovitostí,
nebo na jeho pokyn pracovníci provozovatele, je importuje ze souboru CSV. Nájemci se od platformy nic
nedozvědí, dokud správce nemovitostí nepozve nájemce e-mailem do portálu nájemce. Předpisy plateb se
generují od data převzetí, platby se párují s bankovním účtem správce nemovitostí (open banking, nebo výpis
CSV, který správce nemovitostí nahraje) a upomínky jdou jen nájemcům, kteří pozvánku přijali. Platforma
nikdy nepřijímá, nedrží ani nepřeposílá peníze: platby jdou od nájemce na účet pronajímatele (ADR 0002).
Hodnocení rizika nájmu je pro pilot vypnuté a funkce umělé inteligence nejsou součástí tohoto procesu.

### 1.2 Navržené role

- **Správce nemovitostí / pronajímatel = správce údajů** o nájmech a platbách nájemců.
- **Provozovatel platformy = zpracovatel** podle čl. 28 GDPR, se zpracovatelskou smlouvou (oddíl 4)
  podepsanou před prvním importem.
- Pokud správce nemovitostí vede nájmy pro vlastníky bytů, mohou být správci údajů vlastníci, správce
  nemovitostí jejich zpracovatelem a provozovatel dalším zpracovatelem (Q-GDPR-7). Vzor obsahuje
  alternativní ustanovení.
- **Provozovatel = samostatný správce údajů** jen pro uživatelské účty (včetně účtu, který si nájemce
  vytvoří po pozvánce), záznam souhlasů, bezpečnostní a auditní záznamy a vlastní fakturaci.

### 1.3 Přehled otázek

Právník zatím neodpověděl na žádný řádek. Sloupec „Blokuje“ říká, který krok pilotu na odpověď čeká.

| ID | Otázka stručně | Navržená odpověď stručně | Blokuje |
| --- | --- | --- | --- |
| Q-LEASE-5 (a) | Zpracovatelská smlouva před prvním importem, kdo podepisuje | Ano; podepíše oprávněná osoba správce nemovitostí před jakýmkoli importem | první import |
| Q-LEASE-5 (b) | Kdo informuje nájemce (čl. 13/14) a do kdy | Pronajímatel, podle našeho vzoru; nejpozději s pozvánkou | první pozvánku |
| Q-LEASE-5 (c) | Upomínky a e-mail s pozvánkou | Zpracovatel jedná na pokyn; bez souhlasu; upomínky až po propojení | první pozvánku |
| Q-LEASE-5 (d) | Doba uložení skenu a počátečního zůstatku | Doba nájmu plus 3 roky, určuje správce údajů | konec nájmu |
| Q-LEASE-5 (e) | Je událost „imported“ důkazem | Jen prohlášení pronajímatele; přednost má listinný originál | nic |
| Q-LEASE-5 (f) | Hodnocení rizika u nájemců bez účtu | Ne; zůstává vypnuté, dokud není zodpovězena Q-RISK-1 | nic (vypnuto) |
| Q-GDPR-7 | Správce nemovitostí jednající za vlastníky: řetězec rolí | Správce nemovitostí prohlásí svou roli; varianta smlouvy pro dalšího zpracovatele | první import |
| Q-GDPR-8 | Třetí osoby v bankovních údajích | Oprávněný zájem; jen příchozí; nespárované smazat po 90 dnech | bankovní údaje |
| Q-GDPR-9 | Obsah skenů smluv | Jen nájemní dokumenty, žádné doklady totožnosti; upozornění a ustanovení ve smlouvě | první sken |
| Q-GDPR-10 | Výmaz nebo vrácení na konci; chybné importy | Export, poté výmaz do 30 + 30 dnů; chybné importy pseudonymizovat | konec pilotu |
| Q-GDPR-11 | Hosting a další zpracovatelé pilotu | Uvést je v příloze 3; aktualizovat návrh zásad ochrany osobních údajů a kontrolní seznam ke zpracovatelské smlouvě | první import |
| Q-GDPR-2 | 30denní odkladná lhůta výmazu | Přijatelná s možností okamžitého výmazu; záznamy o nájmu zůstávají u pronajímatele | nic |
| Q-GDPR-3 | Texty podmínek a zásad jsou návrhy | Žádná pozvánka, dokud texty nejsou schváleny (Q-LEGAL-5) | první pozvánku |
| Q-GDPR-4 | Souhlas při registraci přes Google/Apple | Upozornění u tlačítka stačí; bez zaškrtávacího pole | první pozvánku |
| Q-GDPR-5 | Doba uložení auditního záznamu | 3 roky; záznamy k nájmu stejně dlouho jako záznamy o nájmu | nic |
| Q-GDPR-6 | Pověřenec pro ochranu osobních údajů | Pro pilot není povinný; kontaktní osoba pro ochranu osobních údajů | nic |

Otázky Q-GDPR-7 až Q-GDPR-11 jsou nové a do `docs/legal-questions.md` byly přidány spolu s tímto podkladem.
Otázky Q-GDPR-1 (údaje o totožnosti po výmazu) se podklad nedotýká: proces existujících nájmů žádnou
totožnost neověřuje.

## 2. Fakta o pilotu

Zdroje: `docs/runbooks/seed-praha.md` oddíl 3b, ADR 0002, 0003, 0009, 0010, `infra/nas/README.md`. Položky
označené † jsou v otevřených pull requestech (#71 zrušení chybného importu, #72 soubor s výpisem, #73 jazyk
pozvánky) a na `main` zatím nejsou. Oddíl 6 uvádí, co jsme nemohli ověřit.

- **Import.** Jeden řádek CSV na nájemce: jméno nájemce, nepovinný e-mail, adresa a označení bytu, šablona
  nájmu, začátek a konec, nájemné, zálohy na služby, kauce a údaj, zda ji pronajímatel už drží, den
  splatnosti, výpovědní doba, IBAN pronajímatele a majitel účtu, variabilní symbol, datum převzetí, podíl
  na platbě, počáteční zůstatek (co nájemce dlužil ke dni převzetí). Nejdřív se zkontroluje celý soubor
  a importuje se v jedné transakci. Nájem se vytvoří jako běžící, s událostí `imported` („podepsáno mimo
  platformu“) v protokolu událostí řetězeném otisky. Tato událost obsahuje částky, data, variabilní symbol
  a zdroj, žádná jména.
- **Kdo importuje.** Správce nemovitostí ve webové administraci, nebo pracovníci provozovatele příkazem
  `terractl leases import`. V druhém případě protokol událostí ani auditní záznam (`lease.import`, zdroj
  `terractl`) neuvádějí žádného uživatele.
- **Nájemci nejsou kontaktováni.** Nájemci importovaného nájmu nepřijde žádný e-mail ani push oznámení,
  dokud ho pronajímatel nepozve ze stránky nájmu. E-mail s pozvánkou (česky, nebo anglicky †) uvádí
  pronajímatele a byt, obsahuje odkaz a říká, že nic dalšího nepřijde, pokud se nájemce nepřihlásí. Nájemce
  je s nájmem propojen až po přihlášení pozvanou, ověřenou adresou. Upomínky (3 dny před splatností, 1 den
  po ní, eskalace po 7 dnech) jdou jen propojeným nájemcům.
- **Sken.** Pronajímatel může přiložit sken listinné smlouvy (PDF, JPEG nebo PNG, do 20 MB). Novější sken
  jej nahradí jako sken smlouvy daného nájmu; dřívější soubor zůstává mezi dokumenty nájmu. Pronajímatel
  nemá operaci pro smazání skenu.
- **Bankovní údaje.** Transakce na účtu pronajímatele: datum, částka, měna, variabilní, specifický
  a konstantní symbol, číslo a název protiúčtu, zpráva. Přicházejí přes poskytovatele open bankingu (jen
  čtení) nebo z výpisu CSV, který správce nemovitostí nahraje †. Výpis proto obsahuje plátce, kteří nejsou
  nájemci. Auditní záznam uchovává název souboru, jeho SHA-256 a počty, nikoli řádky †. Variabilní symbol,
  specifický symbol a přesná částka se párují automaticky; cokoli jiného je návrh, který potvrzuje
  pronajímatel.
- **Chybný import.** Importovaný nájem bez zaznamenané platby lze s uvedením důvodu zrušit a importovat
  znovu †. Zůstává uložen ve stavu `cancelled`; důvod je v protokolu událostí a v auditním záznamu.
- **Záznamy, do nichž lze jen přidávat.** Události nájmu a účetní zápisy nemůže aplikace měnit ani mazat
  (ADR 0009). Nenašli jsme žádnou úlohu, která by po uplynutí doby uložení mazala údaje o nájmech nebo
  bankovní údaje.
- **Hodnocení rizika.** Pro pilot vypnuté: nepočítá se, neukládá ani nezobrazuje `[ověřit]`.
- **Umělá inteligence.** Texty inzerátů, shrnutí žádostí a moderace v produktu existují, ale nejsou součástí
  tohoto procesu. Výstup umělé inteligence je vždy návrh, který schvaluje člověk (ADR 0003). Přepínač
  záložního cloudového řešení je vypnutý (Q-AI-1).
- **Hosting.** Vlastní server provozovatele v České republice, dostupný jen přes Cloudflare Tunnel (žádné
  otevřené příchozí porty). Denní zálohy databáze, ve výchozím nastavení uchovávané 14 dnů; šifrování záloh
  `[ověřit]`.

## 3. Otázky s navrženými odpověďmi

Každý blok končí stejnými dvěma řádky. „Odpověď právníka“ je prázdná, dokud ji právník nevyplní.

### 3.1 Q-LEASE-5 Nájemci importovaných nájmů bez účtu

Otázka, jak je zapsána v `docs/legal-questions.md` (zde v českém překladu):

> Pronajímatel (nebo náš concierge příkazem `terractl leases import`) importuje nájmy podepsané na papíře:
> jména, případně e-maily, podíly na platbě a dluh ke dni převzetí u nájemců, kteří nemají účet a nikdy
> nepřijali naše podmínky ani zásady ochrany osobních údajů; pronajímatel může nahrát sken listinné smlouvy
> (se všemi osobními údaji, které obsahuje). Náš předpoklad: správcem těchto údajů je pronajímatel (právní
> základ čl. 6 odst. 1 písm. b) plnění nájemní smlouvy a čl. 6 odst. 1 písm. f)/c) pro záznamy o platbách),
> provozovatel je zpracovatelem podle čl. 28.

**Navržená odpověď k předpokladu.** Ponechat. Souhlas nájemce není právním základem a pro import není
potřeba: pronajímatel tyto údaje už zpracovává, aby plnil nájemní smlouvu (čl. 6 odst. 1 písm. b)), vedl
účetní a daňovou evidenci (čl. 6 odst. 1 písm. c)) a vymáhal dluhy (čl. 6 odst. 1 písm. f)). Přesun záznamů
do nástroje provozovaného zpracovatelem mění prostředky, nikoli účel. Správce nemovitostí, který není
stranou nájemní smlouvy, je předmětem Q-GDPR-7.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (a) Zpracovatelská smlouva před prvním importem

**Otázka.** Vyžaduje to zpracovatelskou smlouvu (smlouva s pronajímatelem s přílohou o zpracování, viz
Q-LEGAL-1) přijatou před prvním importem, a kdo ji podepisuje za organizaci, kterou zavádí concierge?

**Navržená odpověď.** Ano. Čl. 28 odst. 3 vyžaduje písemnou smlouvu (elektronická forma postačí, čl. 28
odst. 9) dříve, než se zpracovatel údajů dotkne.

1. Pro pilot je zpracovatelská smlouva v oddílu 4 samostatným dokumentem podepsaným oběma stranami, nikoli
   odsouhlasením kliknutím.
2. Za správce nemovitostí ji podepisuje jeho statutární orgán nebo osoba s plnou mocí, za provozovatele
   jeho statutární orgán. Přijetí pozvánky vlastníka v produktu není podpisem zpracovatelské smlouvy.
3. Pracovníci provozovatele importují soubor až poté, co je zpracovatelská smlouva účinná, a na písemný
   pokyn, který uvádí organizaci, soubor a datum převzetí (odst. 4.2 vzoru). Provozovatel pokyn uchovává.
4. Později, pro samoobslužné pronajímatele: zpracovatelská smlouva se stane přílohou podmínek pro
   pronajímatele a přijímá se v produktu před zpřístupněním funkce importu, se záznamem verze, osoby a času.

Technický úkol, nikoli právní otázka: auditní záznam o importu provedeném provozovatelem by měl uvádět
pracovníka a pokyn.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (b) Informační povinnost vůči nájemcům

**Otázka.** Kdo plní informační povinnost podle čl. 14 vůči těmto nájemcům (pronajímatel, podle vzoru,
který poskytneme?) a do kdy?

**Navržená odpověď.** Pronajímatel jako správce údajů. Provozovatel nemá vůči nájemci bez účtu vlastní
povinnost a pomáhá vzorem (čl. 28 odst. 3 písm. e)).

1. Pokud pronajímatel získal údaje od nájemce při podpisu nájemní smlouvy, použije se čl. 13 a novinkou je
   nový příjemce (zpracovatel). Pokud správce nemovitostí získal údaje od vlastníka, použije se na správce
   nemovitostí čl. 14.
2. Lhůta, kterou navrhujeme pro oba případy: do jednoho měsíce od importu (čl. 14 odst. 3 písm. a)),
   v každém případě nejpozději s e-mailem s pozvánkou, který by měl na informaci odkazovat (dnes
   neodkazuje).
3. Nájemci, kteří nikdy pozváni nebudou, dostanou informaci obvyklou cestou pronajímatele (dopis, e-mail,
   roční vyúčtování služeb).
4. Zpracovatelská smlouva k tomu správce údajů zavazuje (odst. 5.2 vzoru). Vzor informace připravíme, až
   budou vyjasněny role: totožnost správce údajů, účely, právní základy, kategorie údajů, provozovatel jako
   zpracovatel, doba uložení, práva, stížnost u Úřadu pro ochranu osobních údajů (ÚOOÚ).
5. Když si pozvaný nájemce vytvoří účet, vztahují se na údaje o účtu vlastní zásady ochrany osobních údajů
   provozovatele (Q-GDPR-3).

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (c) Upomínky plateb a e-mail s pozvánkou

**Otázka.** Smí platforma takovým nájemcům vůbec posílat upomínky plateb? Dnes neposíláme nic (žádný
e-mail, žádné push oznámení), dokud pronajímatel nájemce nepozve a nájemce se nepřihlásí pozvanou, ověřenou
adresou. Samotný e-mail s pozvánkou se odesílá na pokyn pronajímatele: je to úkon zpracovatele, nebo náš
vlastní marketing, a vyžaduje předchozí souhlas nájemce?

**Navržená odpověď.**

1. **Upomínky: ano, ale jen propojeným nájemcům.** Upomínka na nájemné je servisní zpráva pronajímatele
   v rámci nájmu, odeslaná zpracovatelem (čl. 6 odst. 1 písm. b) nebo f) na straně pronajímatele). Nájemci,
   kteří nejsou propojeni, od platformy nedostanou nic; pronajímatel je upomíná vlastními prostředky.
2. **Pozvánka: úkon zpracovatele, bez předchozího souhlasu.** Každou pozvánku spouští pronajímatel pro
   jednoho nájemce, na adresu, kterou má pronajímatel z nájemní smlouvy. Chápeme ji jako servisní zprávu,
   nikoli obchodní sdělení (§ 2 písm. f) a § 7 zákona č. 480/2004 Sb.), protože dává nájemci přístup
   k záznamům o jeho vlastním nájmu a nic nepropaguje.
3. **Podmínky, které dodržujeme:** jeden e-mail na jeden úkon pronajímatele, žádné automatické opakování,
   žádný marketingový obsah, pronajímatel a byt jsou jmenováni, e-mail říká, že jeho ignorování nemá žádné
   následky, a adresa se nepoužije k ničemu jinému, dokud se nájemce nepřihlásí.
4. **Riziko, které má právník zvážit:** e-mail vyzývá nájemce, aby si vytvořil účet u provozovatele, což by
   bylo možné chápat jako propagaci služby provozovatele. Pokud to právník uvidí takto, záložní řešení je,
   že platforma jen vygeneruje odkaz a pronajímatel jej odešle z vlastní schránky nebo v listinné podobě.
5. Právníka žádáme o revizi textu: klíč `lease_invitation` v
   `services/api/internal/notify/messages/cs.json` a `en.json`.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (d) Doba uložení skenu a počátečního zůstatku

**Otázka.** Doba uložení skenu a počátečního zůstatku po skončení nájmu (Q-LEASE-3).

**Navržená odpověď.** Dobu určuje správce údajů; zpracovatelská smlouva obsahuje výchozí hodnotu.

1. Výchozí hodnota: doba nájmu plus 3 roky po skončení a vypořádání nájmu (obecná promlčecí lhůta, § 629
   odst. 1 občanského zákoníku), déle jen po dobu, kdy probíhá spor.
2. Poté se sken smaže a jména a e-maily v záznamech o nájmu se smažou nebo pseudonymizují. Počáteční
   zůstatek zůstává v účetních zápisech jako částka bez jména.
3. Účetní doklady, které musí pronajímatel uchovávat déle (§ 31 zákona č. 563/1991 Sb.: 5 a 10 let), jsou
   vlastním archivem pronajímatele: pronajímatel si je exportuje (přehled nájemného, účetní zápisy);
   platforma tímto archivem není.
4. Otevřený rozpor pro právníka: návrh zásad ochrany osobních údajů (oddíl 5) uvádí 10 let pro „smlouvy
   a dokumenty“, zatímco Q-LEASE-3 a Q-GDPR-1 navrhují 3 roky po skončení nájmu.
5. Nic z toho zatím není automatizováno (žádná úloha pro dobu uložení, žádné mazání skenu pronajímatelem).

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (e) Událost „imported“ jako důkaz

**Otázka.** Je událost „imported“ v řetězci otisků („podepsáno mimo platformu“, s provozovatelem nebo
pronajímatelem jako původcem) dostatečným důkazem, když platforma podpisy nikdy neviděla?

**Navržená odpověď.** Je důkazem jen jedné věci: že v daný den pronajímatel, nebo provozovatel na pokyn
pronajímatele, prohlásil nájem s těmito podmínkami a že záznam nebyl později změněn.

1. Nedokazuje ani podpisy, ani obsah listinné smlouvy. Listinný originál zůstává u pronajímatele a má
   přednost; sken je kopie pro pohodlí.
2. Zpracovatelská smlouva a podmínky pro pronajímatele říkají, že za přesnost importovaných údajů odpovídá
   pronajímatel a že je provozovatel proti listinné smlouvě neověřuje (odst. 5.1 vzoru).
3. Portál nájemce by měl uvádět, že nájem byl uzavřen mimo platformu a že údaje zadal pronajímatel
   `[ověřit text v portálu]`.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

#### (f) Hodnocení rizika u nájemců bez účtu

**Otázka.** Smí se hodnocení rizika nájmu (Q-RISK-1) počítat u nájemců, kteří nikdy neměli účet a nebyli
informováni?

**Navržená odpověď.** Ne. Hodnocení zůstává pro pilot vypnuté: nepočítá se, neukládá ani nezobrazuje. Zapne
se až poté, co bude zodpovězena Q-RISK-1 (profilování, informování nájemců, posouzení vlivu na ochranu
osobních údajů) a dotčení nájemci budou informováni. Zpracovatelská smlouva to stanoví (odst. 4.4 vzoru).

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.2 Q-GDPR-7 Správce nemovitostí jednající za vlastníky (nová)

**Otázka.** Q-LEASE-5 a Q-LEGAL-1 předpokládají „pronajímatel = správce údajů, provozovatel = zpracovatel“.
Zákazníkem pilotu je správce nemovitostí. Pokud vede nájmy pro vlastníky bytů, je správcem údajů, nebo
zpracovatelem vlastníků s provozovatelem jako dalším zpracovatelem (čl. 28 odst. 2 a 4)? Kdo podepisuje
zpracovatelskou smlouvu a kdo informuje nájemce?

**Navržená odpověď.**

1. Správce nemovitostí uvede svou roli ve zpracovatelské smlouvě (odst. 1.3 vzoru, dvě varianty).
2. **Varianta A, správce údajů:** správce nemovitostí je v nájemních smlouvách pronajímatelem, nebo sám
   rozhoduje, proč a jak se údaje o nájmech zpracovávají (vybral nástroj, nájemné přichází na jeho účet).
   Podepisuje jako správce údajů.
3. **Varianta B, zpracovatel vlastníků:** správce nemovitostí jedná na základě příkazní smlouvy nebo smlouvy
   o správě a podle pokynů vlastníků. Potvrdí, že vlastníci písemně povolili dalšího zpracovatele,
   a provozovatel podepisuje jako další zpracovatel se stejnými povinnostmi. Informační povinnost zůstává
   na vlastnících; správce nemovitostí informaci doručuje za ně.
4. Portfolio s oběma druhy bytů se podepisuje jako varianta B pro byty vlastníků a jako varianta A pro
   vlastní byty správce nemovitostí.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.3 Q-GDPR-8 Třetí osoby v bankovních údajích (nová)

**Otázka.** Párování čte každou transakci připojeného účtu nebo nahraného výpisu, včetně plátců, kteří
nejsou nájemci, a plateb, které s nájemným nesouvisejí. Jaký je právní základ, co je nutné minimalizovat
nebo smazat a kdo tyto osoby informuje?

**Navržená odpověď.**

1. **Právní základ:** oprávněný zájem pronajímatele na identifikaci příchozích plateb (čl. 6 odst. 1
   písm. f)) a jeho povinnosti při vedení účetnictví (čl. 6 odst. 1 písm. c)). Provozovatel je
   zpracovatelem. Údaje dodává sám majitel účtu, prostřednictvím vlastního souhlasu u poskytovatele open
   bankingu nebo vlastním souborem.
2. **Informování:** na plátce z řad třetích osob se vztahuje obecná informace pronajímatele; informovat
   každého z nich by vyžadovalo nepřiměřené úsilí (čl. 14 odst. 5 písm. b)).
3. **Minimalizace:** uchovávat jen příchozí transakce. Nespárované zůstávají 90 dnů pro ruční párování,
   poté se smažou s výjimkou otisku, který brání tomu, aby byl stejný řádek importován dvakrát. Zda se dnes
   ukládají odchozí transakce, je `[ověřit]`.
4. **Doporučení ve zpracovatelské smlouvě:** připojit nebo nahrát jen účet, na který přichází nájemné,
   a omezit výpis na příchozí platby tam, kde to banka umožňuje (odst. 5.4 vzoru).
5. **Viditelnost:** číslo a název protiúčtu se zobrazují jen uživatelům pronajímatele, nikdy jiným nájemcům
   `[ověřit]`.
6. Dnes se nic nemaže automaticky.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.4 Q-GDPR-9 Obsah skenů smluv (nová)

**Otázka.** Sken listinné nájemní smlouvy často obsahuje rodná čísla, čísla občanských průkazů, členy
domácnosti nebo ručitele a někdy i kopii dokladu totožnosti. Smí provozovatel uložit cokoli, co sken
obsahuje, a co musí produkt dělat?

**Navržená odpověď.**

1. Sken je nepovinný. Provozovatel jej ukládá jako zpracovatel na pokyn správce údajů; správce údajů
   odpovídá za to, že má právní základ pro každý údaj, který sken obsahuje.
2. Zpracovatelská smlouva a upozornění při nahrávání omezují obsah: jen nájemní smlouva, její dodatky
   a předávací protokol. Žádné kopie dokladů totožnosti (zákon č. 269/2021 Sb., o občanských průkazech,
   `[§ doplnit]`), žádné dokumenty se zvláštními kategoriemi údajů; rodná čísla lze začernit (§ 13c zákona
   č. 133/2000 Sb.).
3. Sken vidí uživatelé pronajímatele s právy k danému nájmu a propojení nájemci tohoto nájmu a nečte jej
   umělá inteligence ani OCR `[ověřit]`.
4. Pronajímatel musí mít možnost nechat sken smazat. Dnes je to úkon provozovatele na žádost; operace
   smazání pro pronajímatele je technický úkol.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.5 Q-GDPR-10 Výmaz nebo vrácení na konci a chybné importy (nová)

**Otázka.** Čl. 28 odst. 3 písm. g) vyžaduje výmaz nebo vrácení po ukončení služby. Do událostí nájmu
a účetních zápisů lze jen přidávat, chybný import se zruší, ale zůstává uložen, a zálohy uchovávají údaje
po svou dobu uložení. Co je nutné smazat, do kdy, a smí si provozovatel něco ponechat?

**Navržená odpověď.**

1. **Konec pilotu nebo smlouvy:** do 30 dnů provozovatel předá export (nájmy, platby, účetní zápisy,
   protokol událostí, skeny). Do dalších 30 dnů smaže produkční údaje postupem provozovatele, protože
   aplikace sama události mazat nemůže. Zálohy vyprší podle vlastního harmonogramu (14 dnů `[ověřit]`).
   Provozovatel výmaz písemně potvrdí (článek 13 vzoru).
2. **Co si provozovatel ponechá jako samostatný správce údajů:** zpracovatelskou smlouvu, pokyny, které
   obdržel, a auditní stopu úkonů vlastních pracovníků, pokud možno bez údajů nájemců, po dobu 3 let.
3. **Chybný import:** 30 dnů po zrušení se jména, e-maily a adresa zrušeného nájmu pseudonymizují;
   technický záznam (identifikátory, čas, důvod) zůstává. Důvod nesmí obsahovat osobní údaje; formulář to
   uvádí.
4. **Řetězec otisků:** u importovaného nájmu obsahují data událostí, která jsme kontrolovali,
   identifikátory, částky, data a otisky souborů, nikoli jména (důvod zrušení je volný text), takže
   pseudonymizace měnitelných záznamů se považuje za výmaz. Zda to stačí, je otázka Q-LEASE-3.
5. Nic z toho zatím není implementováno.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.6 Q-GDPR-11 Hosting a další zpracovatelé pilotu (nová)

**Otázka.** Pilot běží na vlastním serveru provozovatele v České republice za Cloudflare Tunnel. Návrh
zásad ochrany osobních údajů a `docs/legal/dpa-checklist.md` to od prosince 2026 uvádějí (vlastní server
místo Hetzneru, Cloudflare jako příjemce k ověření); ADR 0012 dál popisuje pozdější variantu u Hetzneru.
Které další zpracovatele je nutné uvést, s jakým nástrojem předání a která bezpečnostní opatření má
zpracovatelská smlouva slibovat?

**Navržená odpověď.**

1. Cloudflare je dalším zpracovatelem: zakončuje TLS a technicky může vidět provoz. Je uveden v příloze 3
   se svým nástrojem předání (rozhodnutí o odpovídající ochraně pro certifikované společnosti z USA nebo
   standardní smluvní doložky `[ověřit]`).
2. Poskytovatel doručování e-mailů je dalším zpracovatelem (vidí adresu nájemce a text pozvánek a upomínek)
   `[doplnit provider]`.
3. Poskytovatel open bankingu je uveden jen tehdy, pokud správce nemovitostí připojí účet tímto způsobem;
   jeho role (další zpracovatel, nebo samostatný správce údajů podle předpisů o platebních službách) je
   `[ověřit]`.
4. Pronajímatel uděluje obecné povolení pro uvedené další zpracovatele, s oznámením změny 30 dnů předem
   a s právem vznést námitku (článek 8 vzoru).
5. Příloha 2 slibuje jen opatření, která na pilotním serveru skutečně platí. Před prvním importem
   provozovatel potvrdí šifrování záloh, kopii záloh mimo server a zkoušku obnovy (oddíl 6).
6. Návrh zásad ochrany osobních údajů a kontrolní seznam ke zpracovatelské smlouvě se před prvním importem
   aktualizují podle skutečných příjemců v pilotu.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.7 Q-GDPR-2 Odkladná lhůta výmazu

**Otázka.** Výmaz plánujeme 30 dnů po žádosti a umožňujeme jej zrušit. Je to slučitelné s požadavkem „bez
zbytečného odkladu“ (čl. 17)?

**Pohled pilotu.** Pozvaný nájemce, který si vytvořil účet, může požádat o výmaz účtu.

**Navržená odpověď.** Přijatelné, pokud je žádost ihned potvrzena, uživatel může požádat o okamžitý výmaz
a celý proces skončí do jednoho měsíce (čl. 12 odst. 3); aby zůstala rezerva, mohla by se odkladná lhůta
zkrátit na 14 dnů. Výmazem účtu se nevymažou záznamy o nájmu, jejichž správcem je pronajímatel: nájemce je
o tom informován a provozovatel žádost předá pronajímateli (článek 10 vzoru).

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.8 Q-GDPR-3 Texty souhlasů a jejich verze

**Otázka.** V záznamu souhlasů je zaznamenána verze `2026-10` podmínek a zásad ochrany osobních údajů;
samotné dokumenty zatím nejsou napsány.

**Pohled pilotu.** Texty nyní existují jako návrhy (`packages/attributes/legal/{cs,en}/`, označené
`draft: true`, Q-LEGAL-1 a Q-LEGAL-5). Pozvaný nájemce je přijímá při vytvoření účtu.

**Navržená odpověď.** Skutečnému nájemci se neodešle žádná pozvánka, dokud nejsou podmínky a zásady ochrany
osobních údajů schváleny (Q-LEGAL-5). Import a párování na těchto textech nezávisí, jen na zpracovatelské
smlouvě, takže pilot může začít bez pozvánek, pokud se schválení opozdí.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.9 Q-GDPR-4 Souhlas při registraci přes sociální účet

**Otázka.** Uživatelé, kteří se registrují přes Google nebo Apple, přijímají podmínky tím, že pokračují
(upozornění na přihlašovací stránce), což se zaznamená s aktuální verzí. Je nutné výslovné zaškrtávací
pole?

**Pohled pilotu.** Pozvaný nájemce se takto může přihlásit, pozvanou adresou, pokud je přihlášení přes
sociální účet pro pilot zapnuté `[ověřit]`.

**Navržená odpověď.** Bez zaškrtávacího pole. Jasné upozornění u tlačítka, že pokračování znamená přijetí
podmínek, k uzavření smlouvy stačí (§ 1751 občanského zákoníku). Zásady ochrany osobních údajů jsou
informací podle čl. 13, nikoli něčím, s čím se souhlasí, takže upozornění říká „seznámil(a) jsem se“,
nikoli „souhlasím“. Souhlas s marketingem se k tomu nepřipojuje.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.10 Q-GDPR-5 Doba uložení auditního záznamu

**Otázka.** Auditní události uchovávají IP adresy bez časového omezení. Návrh v souboru: 3 roky.

**Pohled pilotu.** Auditní záznam eviduje importy, pozvánky, nahrání výpisů (název souboru, SHA-256, počty)
a důvod zrušeného importu.

**Navržená odpověď.** 3 roky od události. Záznamy k nájmu se uchovávají stejně dlouho jako záznamy o nájmu
(Q-LEASE-5 (d)), protože dokládají pokyny správce údajů. IP adresy se ze záznamů odstraní po 12 měsících.
Pole s volným textem (důvod zrušení, název souboru) by neměla obsahovat osobní údaje.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.11 Q-GDPR-6 Pověřenec pro ochranu osobních údajů

**Otázka.** Je pověřenec pro ochranu osobních údajů povinný (čl. 37: rozsáhlé pravidelné monitorování
prostřednictvím hodnocení rizika nájmu a párování plateb?), nebo stačí kontaktní osoba pro ochranu osobních
údajů?

**Navržená odpověď.** Pro pilot není povinný: asi 60 nájmů jednoho správce nemovitostí není rozsáhlé
zpracování, hodnocení rizika je vypnuté a nezpracovávají se žádné zvláštní kategorie údajů (čl. 37 odst. 1
písm. b) a c)). Provozovatel určí kontaktní osobu pro ochranu osobních údajů `[doplnit]`. Znovu posoudit
před veřejným spuštěním a před zapnutím hodnocení rizika.

- Stav: návrh, neschváleno právníkem.
- Odpověď právníka (ano / ne / upravit): zatím nezodpovězeno.

### 3.12 Související otázky, na které zde neodpovídáme

| ID | Proč je pro pilot důležitá |
| --- | --- |
| Q-LEGAL-1 | Revize návrhů podmínek a zásad ochrany osobních údajů; smlouva s pronajímatelem s přílohou o zpracování osobních údajů |
| Q-LEGAL-5 | Schválení právních textů před pilotem se skutečnými uživateli; blokuje pozvánky (oddíl 3.8) |
| Q-LEASE-3 | Protokol událostí a účetní zápisy, do nichž lze jen přidávat, oproti výmazu; rozhoduje o 3.1 (d) a 3.5 |
| Q-RISK-1 | Profilování a posouzení vlivu na ochranu osobních údajů u hodnocení rizika; v pilotu vypnuté. Předpokládáme, že dokud je vypnuté, posouzení vlivu není potřeba |
| Q-IMP-1 | Vstup pracovníka do účtu uživatele bez jeho vyrozumění; pracovníci provozovatele mohou kvůli podpoře vstoupit do účtu správce nemovitostí |
| Q-AI-1 | Záložní cloudový jazykový model (LLM); přepínač zůstává vypnutý |

## 4. Vzor: Smlouva o zpracování osobních údajů

> **PRACOVNÍ NÁVRH k právní revizi. Stav: návrh, neschváleno právníkem.** Text není platný, dokud jej
> neschválí právník provozovatele. Hodnoty v hranatých závorkách je nutné doplnit nebo ověřit. Lhůty a částky
> v závorkách jsou návrhy.

**SMLOUVA O ZPRACOVÁNÍ OSOBNÍCH ÚDAJŮ**

uzavřená podle čl. 28 odst. 3 nařízení Evropského parlamentu a Rady (EU) 2016/679, obecného nařízení
o ochraně osobních údajů (dále jen „GDPR“)

**Smluvní strany**

1. **[název nebo jméno a příjmení]**, IČO [doplnit], se sídlem [doplnit], zapsaná v [doplnit], zastoupená
   [doplnit] (dále jen „**Správce**“)
2. **[obchodní firma provozovatele platformy TerraReality]**, IČO [doplnit], se sídlem [doplnit], zapsaná
   v obchodním rejstříku vedeném [doplnit], zastoupená [doplnit] (dále jen „**Zpracovatel**“)

Pojmem „Správce“ se v této smlouvě rozumí správce osobních údajů podle čl. 4 bodu 7 GDPR, nikoli správce
nemovitostí.

### 1. Úvodní ustanovení

1.1 Zpracovatel provozuje platformu TerraReality (dále jen „Platforma“) a poskytuje Správci služby evidence
nájmů a plateb na základě [smlouvy o pilotním provozu / podmínek užívání] ze dne [doplnit] (dále jen „Hlavní
smlouva“).

1.2 Při poskytování služeb zpracovává Zpracovatel pro Správce osobní údaje nájemníků a dalších osob. Tato
smlouva upravuje práva a povinnosti stran při tomto zpracování.

1.3 [Varianta A] Správce prohlašuje, že je ve vztahu k osobním údajům podle Přílohy 1 správcem, protože je
pronajímatelem nebo sám určuje účely a prostředky jejich zpracování.

[Varianta B] Správce prohlašuje, že osobní údaje podle Přílohy 1 zpracovává jako zpracovatel pro vlastníky
nemovitostí (pronajímatele), že má jejich písemné povolení zapojit Zpracovatele jako dalšího zpracovatele
podle čl. 28 odst. 2 GDPR a že povinnosti z této smlouvy odpovídají povinnostem, které má vůči vlastníkům.
Ustanovení o Správci se v takovém případě použijí přiměřeně. [Vybrat variantu, viz Q-GDPR-7.]

1.4 Zpracovatel nepřijímá, nedrží ani nepřeposílá peněžní prostředky. Platby jdou přímo z účtu nájemníka
na účet pronajímatele.

### 2. Předmět a doba zpracování

2.1 Předmětem smlouvy je zpracování osobních údajů v rozsahu a k účelu podle Přílohy 1.

2.2 Zpracování trvá po dobu účinnosti Hlavní smlouvy a dále po dobu nutnou ke splnění povinností podle
článku 13 této smlouvy.

2.3 První import nájmů do Platformy se provede až po nabytí účinnosti této smlouvy.

### 3. Povaha a účel zpracování

3.1 Povahu a účel zpracování, kategorie subjektů údajů a kategorie osobních údajů popisuje Příloha 1.

3.2 Zpracovatel nezpracovává osobní údaje podle Přílohy 1 pro vlastní účely. Výjimkou je zpracování podle
článku 15 této smlouvy.

### 4. Pokyny Správce

4.1 Zpracovatel zpracovává osobní údaje jen na základě doložených pokynů Správce. Doloženým pokynem je:

- a) tato smlouva a její přílohy,
- b) úkon, který Správce nebo jím pověřený uživatel provede v Platformě, zejména import nájmů, nahrání skenu
  smlouvy, připojení bankovního účtu nebo nahrání výpisu, potvrzení spárování platby, odeslání pozvánky
  nájemníkovi a zrušení chybného importu,
- c) písemný pokyn kontaktní osoby Správce, i e-mailem.

4.2 Požádá-li o to Správce, provede import nájmů ze souboru předaného Správcem pracovník Zpracovatele. Pokyn
musí být písemný a musí uvádět organizaci Správce, předaný soubor a datum převzetí nájmů. Zpracovatel pokyn
eviduje a předaný soubor po importu do [7] dnů smaže.

4.3 Zpracovatel neodešle nájemníkovi převzatého nájmu žádnou zprávu, dokud mu Správce nedá pokyn k odeslání
pozvánky do portálu nájemníka. Upomínky a oznámení o platbách zasílá jen nájemníkům, kteří pozvánku přijali
a přihlásili se ověřenou e-mailovou adresou.

4.4 Zpracovatel nepočítá, neukládá ani nezobrazuje hodnocení rizika nájmu, dokud se na tom strany písemně
nedohodnou. [Viz Q-LEASE-5 (f) a Q-RISK-1.]

4.5 Zpracovatel Správce neprodleně upozorní, pokud podle jeho názoru pokyn porušuje GDPR nebo jiný předpis
o ochraně údajů. Do vyjasnění může provedení pokynu odložit.

4.6 Ukládá-li Zpracovateli zpracování právo Evropské unie nebo České republiky, informuje o tom Správce před
zpracováním, pokud to tento předpis nezakazuje.

### 5. Povinnosti Správce

5.1 Správce odpovídá za to, že má pro zpracování právní titul, že jsou importované údaje přesné a odpovídají
platným nájemním smlouvám a že je oprávněn je Zpracovateli předat. Zpracovatel správnost údajů proti
listinným smlouvám neověřuje.

5.2 Správce zajistí splnění informační povinnosti podle čl. 13 a 14 GDPR vůči nájemníkům, včetně informace
o zapojení Zpracovatele, a to do [jednoho měsíce] od importu, nejpozději však spolu s pozvánkou do portálu
nájemníka. Zpracovatel k tomu poskytne vzor. [Viz Q-LEASE-5 (b).]

5.3 Správce nahrává jako sken jen nájemní smlouvu, její dodatky a předávací protokol. Nenahrává kopie
dokladů totožnosti ani dokumenty se zvláštními kategoriemi osobních údajů. [Viz Q-GDPR-9.]

5.4 Správce připojí nebo nahraje jen údaje z účtu, na který přijímá platby nájemného, a je-li to možné,
omezí výpis na příchozí platby. [Viz Q-GDPR-8.]

5.5 Správce určí kontaktní osobu pro pokyny a oznámení: [doplnit]. Správce odpovídá za to, komu ve své
organizaci přidělí přístup do Platformy.

### 6. Mlčenlivost

6.1 Zpracovatel zajistí, že osoby oprávněné zpracovávat osobní údaje jsou zavázány mlčenlivostí nebo se
na ně vztahuje zákonná povinnost mlčenlivosti. Povinnost trvá i po skončení této smlouvy.

6.2 Přístup k osobním údajům mají jen pracovníci Zpracovatele, kteří jej potřebují pro podporu, údržbu
a bezpečnost Platformy.

### 7. Zabezpečení

7.1 Zpracovatel přijal a udržuje technická a organizační opatření podle čl. 32 GDPR uvedená v Příloze 2.

7.2 Zpracovatel může opatření měnit, pokud tím nesníží úroveň ochrany. O podstatné změně Správce informuje.

7.3 Přístup pracovníka Zpracovatele k údajům Správce jménem jeho uživatele vyžaduje uvedení důvodu a je
zaznamenán v auditním záznamu.

### 8. Další zpracovatelé

8.1 Správce uděluje Zpracovateli obecné povolení zapojit další zpracovatele uvedené v Příloze 3.

8.2 Zamýšlenou změnu oznámí Zpracovatel Správci nejméně [30] dnů předem. Správce může do [14] dnů
od oznámení vznést odůvodněnou námitku. Nedohodnou-li se strany, může Správce tuto smlouvu i Hlavní smlouvu
vypovědět ke dni účinnosti změny.

8.3 Zpracovatel uloží dalšímu zpracovateli smlouvou stejné povinnosti na ochranu údajů, jaké má podle této
smlouvy, a odpovídá Správci za jejich plnění.

### 9. Předávání do třetích zemí

9.1 Zpracovatel předává osobní údaje mimo Evropský hospodářský prostor jen dalším zpracovatelům uvedeným
v Příloze 3 a jen při splnění podmínek kapitoly V GDPR (rozhodnutí o odpovídající ochraně nebo standardní
smluvní doložky). Nástroj předání uvádí Příloha 3.

### 10. Součinnost při výkonu práv subjektů údajů

10.1 Obdrží-li Zpracovatel žádost subjektu údajů, která se týká údajů podle Přílohy 1, předá ji Správci
do [3] pracovních dnů a sám na ni neodpovídá.

10.2 Zpracovatel poskytne Správci technickou pomoc při vyřízení žádosti: export údajů o nájmu a platbách,
opravu, omezení zpracování a výmaz v rozsahu, který Platforma umožňuje.

10.3 Záznamy v protokolu událostí nájmu a účetní zápisy jsou neměnné. Oprava se provádí novým záznamem,
výmaz podle článku 13 této smlouvy. [Viz Q-LEASE-3 a Q-GDPR-10.]

10.4 Žádost, která se týká účtu uživatele (článek 15 této smlouvy), vyřizuje Zpracovatel jako samostatný
správce.

### 11. Porušení zabezpečení osobních údajů

11.1 Zpracovatel ohlásí Správci porušení zabezpečení osobních údajů bez zbytečného odkladu, nejpozději
do [48] hodin od okamžiku, kdy se o něm dozvěděl.

11.2 Ohlášení obsahuje popis povahy porušení, kategorie a přibližný počet dotčených subjektů a záznamů,
pravděpodobné důsledky, přijatá a navržená opatření a kontaktní osobu. Údaje, které nejsou hned k dispozici,
doplní Zpracovatel postupně.

11.3 Zpracovatel poskytne Správci součinnost při ohlášení dozorovému úřadu a při oznámení subjektům údajů.
Subjekty údajů sám neinformuje bez pokynu Správce.

### 12. Posouzení vlivu a záznamy

12.1 Zpracovatel poskytne Správci informace potřebné pro posouzení vlivu na ochranu osobních údajů a pro
předchozí konzultaci s dozorovým úřadem.

12.2 Zpracovatel vede záznamy o kategoriích činností zpracování podle čl. 30 odst. 2 GDPR.

### 13. Výmaz a vrácení údajů

13.1 Po skončení Hlavní smlouvy umožní Zpracovatel Správci do [30] dnů export údajů: nájmy, předpisy
a platby, účetní zápisy, protokol událostí a skeny smluv.

13.2 Do dalších [30] dnů Zpracovatel osobní údaje podle Přílohy 1 smaže nebo nevratně anonymizuje. Zálohy
se přepíší nejpozději do [14] dnů od výmazu. Výmaz Zpracovatel Správci písemně potvrdí.

13.3 Za trvání smlouvy smaže Zpracovatel jednotlivý nájem nebo sken na pokyn Správce do [30] dnů.

13.4 Údaje chybně importovaného a zrušeného nájmu Zpracovatel po [30] dnech od zrušení pseudonymizuje.
[Viz Q-GDPR-10.]

13.5 Odstavce 13.1 až 13.4 se nepoužijí na údaje, které musí Zpracovatel uchovat podle právního předpisu,
a na údaje, u nichž je samostatným správcem podle článku 15 této smlouvy.

### 14. Audity a kontroly

14.1 Zpracovatel poskytne Správci informace potřebné k doložení, že plní povinnosti podle čl. 28 GDPR.

14.2 Správce může provést audit nejvýše jednou ročně, po oznámení nejméně [30] dnů předem, v pracovní době
a na vlastní náklady. Auditor je vázán mlčenlivostí. Audit nesmí ohrozit bezpečnost údajů jiných zákazníků
Zpracovatele.

14.3 Audit na místě lze nahradit [zprávou nezávislého auditora nebo výsledkem penetračního testu], pokud
s tím Správce souhlasí.

### 15. Zpracování, u nichž je Zpracovatel samostatným správcem

15.1 Zpracovatel je samostatným správcem údajů o účtech uživatelů Platformy, tedy členů organizace Správce
a nájemníků, kteří si po pozvánce vytvoří účet. Jde o přihlašovací údaje, záznam souhlasu s podmínkami,
bezpečnostní a auditní záznamy a údaje pro fakturaci Správci. Toto zpracování se řídí Zásadami ochrany
osobních údajů Platformy.

15.2 Údaje nájemníků podle Přílohy 1 Zpracovatel nepoužije pro vlastní marketing a nespojí je s jinými údaji
pro vlastní účely.

### 16. Odpovědnost

16.1 Každá strana odpovídá za újmu způsobenou porušením GDPR nebo této smlouvy v rozsahu čl. 82 GDPR.

16.2 Omezení náhrady újmy mezi stranami: [doplnit, např. do výše ceny služeb za 12 měsíců; nevztahuje se
na úmysl a hrubou nedbalost].

16.3 Smluvní pokuta: [doplnit, nebo bez smluvní pokuty]. Pojištění odpovědnosti Zpracovatele: [doplnit].

### 17. Odměna a náklady

17.1 Součinnost podle této smlouvy je zahrnuta v ceně služeb podle Hlavní smlouvy. Součinnost nad běžný
rozsah, zejména audit na místě: [doplnit].

### 18. Trvání a ukončení

18.1 Smlouva nabývá účinnosti dnem podpisu oběma stranami a trvá po dobu účinnosti Hlavní smlouvy.

18.2 Každá strana může smlouvu vypovědět bez výpovědní doby, pokud druhá strana podstatně poruší své
povinnosti a nenapraví je do [30] dnů od písemné výzvy.

18.3 Články 6, 13 a 16 trvají i po skončení smlouvy.

### 19. Závěrečná ustanovení

19.1 Smlouva se řídí právem České republiky.

19.2 Změny smlouvy vyžadují písemnou formu; elektronická forma postačí.

19.3 V otázkách ochrany osobních údajů má tato smlouva přednost před Hlavní smlouvou.

19.4 Přílohy 1 až 3 jsou součástí smlouvy.

V [doplnit] dne [doplnit]

Za Správce: [jméno, funkce, podpis]

Za Zpracovatele: [jméno, funkce, podpis]

### Příloha 1: Popis zpracování

- **Subjekty údajů:** Nájemníci a společní nájemníci převzatých nájmů, i ti bez účtu v Platformě. Osoby
  uvedené ve skenu smlouvy (členové domácnosti, ručitel). Plátci, jejichž platby jsou na připojeném účtu nebo
  ve výpisu, i když nejsou nájemníky. Pronajímatel a majitel účtu, je-li fyzickou osobou.
- **Údaje o nájmu:** Jméno a příjmení nájemníka, e-mail (nepovinný), adresa a označení bytu, nájemné, zálohy
  na služby, kauce a údaj o jejím složení, začátek a konec nájmu, výpovědní doba, den splatnosti, podíl na
  platbě, variabilní symbol, datum převzetí, počáteční zůstatek (dluh ke dni převzetí), jazyk komunikace.
- **Údaje o platbách:** Předpisy plateb, úhrady, upomínky a eskalace ode dne převzetí. IBAN a jméno majitele
  účtu pronajímatele. Bankovní transakce: datum, částka, měna, variabilní, specifický a konstantní symbol,
  číslo a název protiúčtu, zpráva pro příjemce.
- **Dokumenty:** Sken listinné nájemní smlouvy (nepovinný) s údaji, které obsahuje.
- **Pozvánka:** E-mail nájemníka, čas a jazyk pozvánky, údaj o propojení s účtem.
- **Zvláštní kategorie údajů:** Cíleně se nezpracovávají; Správce je nenahrává.
- **Účel:** Evidence nájmů, předpisy plateb a platební údaje (QR platba), párování plateb, přehled dluhu,
  upomínky pozvaným nájemníkům, zpřístupnění údajů nájemníkovi v portálu, exporty pro Správce.
- **Operace:** Import a uložení, zobrazení, párování (automaticky při shodě variabilního a specifického
  symbolu a částky, jinak návrh, který potvrzuje Správce), odesílání e-mailů, export, výmaz.
- **Profilování a rozhodování:** Žádné automatizované rozhodování. Hodnocení rizika nájmu je vypnuté. Funkce
  umělé inteligence se v tomto zpracování nepoužívají. [ověřit]
- **Doba uložení:** Po dobu Hlavní smlouvy. Údaje ukončeného nájmu [3 roky] po skončení a vypořádání nájmu,
  neurčí-li Správce jinak. Nespárované bankovní transakce [90 dnů]. [Viz Q-LEASE-5 (d), Q-GDPR-8.]
- **Místo zpracování:** Česká republika, vlastní server Zpracovatele [ověřit]. Další zpracovatelé podle
  Přílohy 3.

### Příloha 2: Technická a organizační opatření

Uvádí se jen opatření, která platí pro server pilotního provozu. Položky s [ověřit] potvrdí Zpracovatel před
podpisem.

1. **Oddělení zákazníků.** Údaje každé organizace jsou v databázi odděleny pravidly na úrovni řádků (row-level
   security); uživatel vidí jen údaje organizací, jichž je členem.
2. **Role.** Přístup uživatelů Správce se řídí rolemi (vlastník, administrátor, makléř, účetní, čtenář,
   investor); investor vidí místo jmen nájemníků iniciály.
3. **Přístup pracovníků Zpracovatele.** Administrace vyžaduje dvoufaktorové přihlášení [ověřit nastavení
   pilotního serveru]. Vstup do účtu uživatele vyžaduje důvod a zaznamenává se.
4. **Auditní záznam.** Import, pozvánka, nahrání výpisu (název souboru, otisk SHA-256, počty) a zrušení
   importu se zaznamenávají.
5. **Neměnné záznamy.** Protokol událostí nájmu je řetězen otisky; aplikace nemůže události ani účetní zápisy
   měnit ani mazat.
6. **Šifrování při přenosu.** Veškerý provoz jde přes TLS; server nemá otevřené příchozí porty a je dostupný
   jen šifrovaným tunelem.
7. **Šifrování v klidu.** Přístupové údaje k bankám a tajné klíče dvoufaktorového přihlášení jsou šifrovány
   na úrovni pole; hesla a přihlašovací tokeny se ukládají jen jako otisk. Šifrování disku: [ověřit].
8. **Zálohy.** Denní záloha databáze, uchování [14] dnů. Šifrování záloh: [ověřit]. Kopie mimo server:
   [ověřit]. Zkouška obnovy: [ověřit, datum].
9. **Nahrané soubory.** Kontrola typu a velikosti; antivirová kontrola [ověřit].
10. **Provozní záznamy.** Přístupové záznamy bez parametrů dotazu a bez tokenů pozvánek, se zkrácenou
    IP adresou; doba uložení [ověřit].
11. **Zranitelnosti.** Automatická kontrola známých zranitelností závislostí při změně kódu. Penetrační test:
    [doplnit termín].
12. **Incidenty.** Písemný postup pro bezpečnostní incidenty včetně lhůty 72 hodin podle čl. 33 GDPR.
13. **Lidé.** Pracovníci s přístupem k údajům jsou zavázáni mlčenlivostí [doplnit].

### Příloha 3: Další zpracovatelé

| Další zpracovatel | Činnost | Místo a nástroj předání |
| --- | --- | --- |
| Cloudflare [doplnit smluvní subjekt] | Šifrovaný tunel a zakončení TLS před serverem | [ověřit: EU a USA, DPF nebo SCC] |
| Poskytovatel e-mailu [doplnit] | Odeslání pozvánek a upomínek (adresa příjemce, text zprávy) | [doplnit] |
| Poskytovatel služby informování o účtu [doplnit; jen při propojení banky] | Čtení transakcí účtu pronajímatele; role [ověřit] | [doplnit] |
| Push notifikace Google a Apple [jen pokud budou v pilotu zapnuty] | Doručení oznámení do mobilní aplikace | [ověřit] |
| Sledování chyb aplikace [doplnit; jen pokud bude zapnuto] | Diagnostika chyb | [doplnit] |
| Úložiště kopie záloh mimo server [doplnit] | Uložení šifrovaných záloh | [doplnit] |

Hosting: Zpracovatel provozuje pilotní server sám, bez dalšího zpracovatele [ověřit].

## 5. Co potřebujeme od právníka

1. Ke každému bloku v oddílu 3: ano, ne, nebo upravenou odpověď. Tabulka v 1.3 může sloužit jako odpovědní
   arch.
2. Roli správce nemovitostí v pilotu: varianta A nebo B v odst. 1.3 vzoru (Q-GDPR-7).
3. Revizi nebo přepsání vzoru v oddílu 4, včetně lhůt v hranatých závorkách, ustanovení o odpovědnosti
   (článek 16) a tří příloh.
4. Informaci pro nájemce podle čl. 13/14, kterou předává správce nemovitostí: právník ji sepíše, nebo
   zreviduje náš návrh, až budou vyjasněny role.
5. Revizi textu e-mailu s pozvánkou v češtině a angličtině (oddíl 3.1 (c)).
6. Rozhodnutí, zda pilot může začít jen s importem a párováním, dříve než budou schváleny podmínky a zásady
   ochrany osobních údajů (oddíl 3.8).
7. Doby uložení: záznamy o nájmu, skeny, nespárované bankovní transakce, auditní záznam, zrušené importy.
8. Seznam dalších zpracovatelů a nástroj předání pro Cloudflare a poskytovatele e-mailu (Q-GDPR-11).
9. Zda je pro pilot potřeba posouzení vlivu na ochranu osobních údajů, dokud je hodnocení rizika vypnuté
   (Q-RISK-1); předpokládáme, že ne.

Odpovědi se zapisují do `docs/legal-questions.md` pod příslušnou otázku, s datem a jménem toho, kdo je
posoudil. Do té doby zůstává každá výše uvedená položka návrhem.

## 6. Co musí provozovatel potvrdit před podpisem

Tato tvrzení se v repozitáři nepodařilo ověřit a výše jsou označena `[ověřit]` nebo `[doplnit]`.

1. Identifikace provozovatele (obchodní firma, IČO, sídlo, zástupce) a správce nemovitostí.
2. Hodnocení rizika je pro pilot vypnuté. Na `main` úloha hodnocení existuje (ADR 0010) a žádný vypínač
   jsme nenašli.
3. Zálohy na pilotním serveru jsou šifrované, existuje kopie mimo server a obnova byla vyzkoušena.
   Repozitář dokumentuje šifrování záloh jen pro hostované uspořádání (ADR 0012).
4. Šifrování disku, antivirová kontrola nahraných souborů a doba uložení provozních záznamů na pilotním
   serveru.
5. Nahraný soubor s výpisem se po zpracování neuchovává, a zda se ukládají odchozí transakce.
6. Nahrání výpisu, zrušení chybného importu a anglická pozvánka jsou sloučeny a nasazeny (#71–#73).
7. Poskytovatel doručování e-mailů, jeho umístění a jeho zpracovatelská smlouva.
8. Zda správce nemovitostí připojuje banku přes open banking (a přes kterého poskytovatele, OQ-21), nebo
   jen nahrává výpisy.
9. Zda jsou pro pilot zapnuta push oznámení, sledování chyb a přihlášení přes Google/Apple.
10. Co portál nájemce zobrazuje o importovaném nájmu: formulace „uzavřeno mimo platformu“, sken, údaje
    o bankovním protiúčtu.
11. Dvoufaktorové přihlášení je pro pracovníky provozovatele na pilotním serveru vynucené.
