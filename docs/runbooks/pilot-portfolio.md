# Runbook: pilot „jeden správce, existující nájmy“

Pilot má jediný cíl: jeden správce nemovitostí převede své běžící papírové nájmy do TerraReality a
měsíc co měsíc v ní vede předpisy, páruje platby z bankovního výpisu, posílá upomínky a exportuje
rent roll. Do pilotu nepatří tržiště a propagace, AI návrhy, Bank iD, platby přes platformu ani
mobilní aplikace v obchodech.

Běží na JODĚ v profilu `prod` (`infra/nas/README.md`). Skutečná data smí dovnitř až po bodech z §1.
Příkazy `terractl` se na nasazeném stacku pouštějí v kontejneru `api`:

    scripts/joda.sh compose prod exec -T api /app/terractl <příkaz>

Soubor z Macu se předá na standardní vstup (`--csv /dev/stdin < soubor.csv`); obraz nemá shell.

## 1. Než vstoupí skutečná data

Výběr z `launch.md`: jen to, co tento pilot potřebuje. Číslo v závorce je sekce `launch.md`.

### Musí být

- [ ] **Vývojové hodnoty jsou přepsané** (§2): vlastní `APP_SECRET_KEY`, hesla databáze, klíče
      imgproxy a S3; `MOCK_IDP` vypnuté. Profil `prod` na JODĚ běží s `APP_ENV=staging`
      (`APP_ENV=prod` vyžaduje ostrý Stripe, Revolut a banku), nebezpečné hodnoty proto api jen
      ohlásí jako varování v logu: po prvním startu log zkontroluj.
- [ ] **Zkouška obnovy** (§3): `pg_restore` poslední zálohy do `terra_restore` podle
      `infra/nas/README.md` „Backups“, se změřeným časem. `make restore-test` zkouší pgBackRest
      hostované varianty, ne zálohy na JODĚ.
- [ ] **Kontakt pro incidenty** (§4): kdo je na telefonu a jak se správce ozve, zapsané v
      `incident.md`.
- [ ] **HTTPS a HSTS** (§5): všech pět hostů odpovídá přes https (TLS končí na Cloudflare), api
      posílá `Strict-Transport-Security` (`docker-compose.prod.yml` to zapíná).
- [ ] **Role `terra_api`** (§5): api a worker se nepřipojují jako vlastník databáze
      (`select usename from pg_stat_activity`).
- [ ] **Právní texty** (§6): revize právníkem (Q-LEGAL-1), podpis verzí (Q-LEGAL-5),
      `TERMS_VERSION` a `PRIVACY_VERSION` odpovídají textům. Pozvaný nájemník i správce je při
      registraci přijímají.
- [ ] **Zpracovatelská smlouva se správcem** (§6, Q-LEASE-5 a Q-GDPR-7): podepsaná před prvním
      importem. Podklad a šablona: `docs/legal/pilot-brief.md` (návrh, právník ho neschválil).
- [ ] **Poskytovatel e-mailu a jeho DPA** (§6): bez `SMTP_ADDR` se e-maily jen logují a nikdo se
      nepřihlásí (přihlášení je odkazem z e-mailu).
- [ ] **Pracovníci provozovatele mají MFA** (§7): `STAFF_REQUIRE_MFA` je mimo vývoj zapnuté.
- [ ] **AI je vypnutá** (§9): `LLM_BASE_URL=` prázdné nebo
      `FEATURE_FLAGS=-ai.attributes,-ai.text,-ai.vision,-ai.moderation,-ai.applications`;
      `ai.cloud_fallback` zůstává vypnutý.
- [ ] **Komunikace v den spuštění** (§10): kdo píše správci a kam se hlásí problém.

### Jinak než v `launch.md`

- **Druhá kopie záloh** (§1, §3): zálohy i média leží na stejném disku jako databáze. Kopie mimo
  JODU zatím neexistuje (čeká na rozhodnutí o úložišti).
- **DNS** (§1): pět CNAME na Cloudflare Tunnel místo záznamů A/AAAA.
- **Tajemství** (§2): jen `infra/nas/.env.prod` (chmod 600) s podmnožinou proměnných z
  `.env.example`; Stripe, FCM, Alertmanager a pgBackRest se netýkají.
- **Antivirus** (§5): `prod` má ClamAV (`docker-compose.prod.yml`). Po startu trvá minuty, než
  načte signatury; do té doby api nahrání souboru odmítne.
- **Dohled** (§4): JODA nemá Prometheus ani Alertmanager. Po nasazení a pak denně:
  `https://$API_DOMAIN/healthz` a `scripts/joda.sh compose prod logs --since 24h backup` (hledej
  `backup ok`, `backup FAILED`).
- **Záznamy o zpracování** (§6): potřeba; DPIA k rizikovému skóre ne, dokud je skóre vypnuté.
- **Smoke test a průchod** (§10): `make smoke` kontroluje stránky tržiště; pro pilot platí
  `/healthz`, hlavičky a právní stránky. Ruční průchod je §3 a §4 tohoto dokumentu na jednom
  zkušebním nájmu.
- **Návrat k předchozí verzi** (§10): `TERRA_TAG` předchozího obrazu a nový `make deploy`;
  databáze jen z denní zálohy (žádné PITR).

### Pilot nepotřebuje

Hetzner a Terraform (§1), pgBackRest (§2, §3), stack observability (§4), penetrační test (§5),
DPA se Stripe, Bank iD, GoCardless, Revolut a Anthropic (§6), import RÚIAN pro vyhledávání a
statický web tržiště (§7), celou sekci Mobil (§8), tunel na Spark (§9).

## 2. Nasazení

První nasazení stacku je ruční krok vlastníka (`infra/nas/README.md`, „First deploy of a
profile“). Než ho spustí, musí existovat:

- kopie záloh mimo JODU a upozornění na výpadek (podmínka rozhodnutí o hostingu);
- datové adresáře `prod` na poolu (databáze jako vlastní dataset), jiné než má `qa`;
- tunel pro `prod`: pět hostů v DNS, pověření a `config-prod.yml` v `infra/nas/cloudflared/` na JODĚ;
- poštovní schránka pro odesílání (`SMTP_*`): bez ní se nikdo nepřihlásí.

Pak jeden příkaz z Macu; hodnoty jsou v soukromých poznámkách k infrastruktuře, ne v repu:

    scripts/joda.sh init-env prod TERRA_SUBNET=<volná /24> TERRA_DB_DIR=<…/prod/db> TERRA_POOL_DIR=<…/prod> \
      APP_DOMAIN=<…> API_DOMAIN=<…> SITE_DOMAIN=<…> IMG_DOMAIN=<…> S3_DOMAIN=<…> && make deploy PROFILE=prod

`init-env` založí `.env.prod` (práva 600) s vlastními tajemstvími a vypíše názvy proměnných, které
zůstaly nevyplněné; existující soubor nepřepíše. `make deploy` s nevyplněným souborem skončí dřív,
než cokoli spustí; u `prod` k tomu patří i prázdné `SMTP_ADDR`. `SMTP_ADDR` a `SMTP_USERNAME` jde
zadat stejně jako domény, `SMTP_PASSWORD` se doplní přímo v souboru na JODĚ a nasazení se
zopakuje. Po startu: `https://$API_DOMAIN/healthz`, `scripts/joda.sh compose prod ps` a log api
kvůli varováním o vývojových hodnotách (§1).

Další nasazení: `make deploy PROFILE=prod`. Těžké úlohy (sestavení obrazů při nasazení, zkouška
obnovy) patří mimo hodiny, kdy správce pracuje: JODA má dvě jádra.

## 3. Správce a jeho nájmy

1. **Účet a organizace** (`seed-praha.md` §3):

       terractl onboard-owner --email <e-mail> --name "<jméno>" --org "<organizace>"

2. **Jazyk zpráv nájemníkům**: výchozí je čeština. Organizace ho mění v nastavení („Jazyk zpráv
   nájemníkům“), jednotlivý nájem sloupcem `language` (`cs`, `en`) v importu nebo při pozvání.
   Platí pořadí: volba při pozvání, nájem, organizace. Nájemník s účtem dostává zprávy v jazyce
   svého účtu.
3. **Import** (sloupce a jejich význam: `seed-praha.md` §3b):

       terractl leases import --org "<organizace>" --csv /dev/stdin --dry-run < najmy.csv
       terractl leases import --org "<organizace>" --csv /dev/stdin < najmy.csv

   Běh nanečisto všechno ověří proti databázi a nic nezapíše. Soubor se importuje celý, nebo
   vůbec. `cutover_on` je den, od kterého platforma nájem sleduje: starší předpisy nevzniknou.
   Soubor obsahuje osobní údaje, do repozitáře nepatří.

4. **Chybný import**: nájem bez spárované platby jde zrušit a naimportovat znovu se stejným
   variabilním symbolem. Zrušení je v auditu a v historii nájmu i s důvodem.

       terractl leases cancel-import --org "<organizace>" --lease <VS>,<VS> --reason "<proč>" --dry-run
       terractl leases cancel-import --org "<organizace>" --lease <VS>,<VS> --reason "<proč>"

   Totéž umí správce na stránce nájmu (karta „Chybný import“). Nájem, na který už je spárovaná
   platba, zrušit nejde.

5. **Pozvánky**: nájemník nedostává žádné e-maily, dokud ho správce nepozve (stránka nájmu) a on se
   nepřihlásí. Do té doby jdou upomínky jen správci.
6. **Adresy mimo Prahu** (volitelné): našeptávač adres a `ruian_id` v importu znají jen region Praha
   (Praha a 12 měst okolo). Má-li správce nájmy jinde, doplň jeho kraj (`seed-praha.md` §1):

       terractl import-ruian --region "kraj:Středočeský kraj" --url official

   `--url official` stáhne poslední měsíční export adres (63 MB) do kontejneru; `--file` bere soubor,
   který v kontejneru už je. Na JODĚ je kraj otázka minut a desítek MB. Celý registr (`--region cz`)
   trvá 54 minut, zabere 0,9 GB a našeptávač pak při čtení z disku odpovídá 5 až 64 sekund (z paměti
   do půl sekundy). Importuj jen kraje, které správce potřebuje, a mimo jeho pracovní hodiny. Import
   nájmů funguje i bez toho: poloha nájmu se vezme z názvu obce v adrese.

## 4. Každý měsíc

1. **Předpisy** vznikají samy z nájmu (nájem a služby, splatnost podle `due_day`). Správce je
   vidí u nájmu a v rent rollu.
2. **Výpis z banky**: správce stáhne z bankovnictví CSV a nahraje ho na stránce Banka („Nahrát
   výpis“), nebo to udělá operátor (`seed-praha.md` §3c):

       terractl bank import --org "<organizace>" --account <IBAN> --csv /dev/stdin --dry-run < vypis.csv
       terractl bank import --org "<organizace>" --account <IBAN> --csv /dev/stdin < vypis.csv

   Sloupce se poznají podle hlavičky; jiné pojmenování řeší mapování (`--map`, ve formuláři
   mapování sloupců), které se uloží u účtu. Kódování UTF-8 i windows-1250, soubor do 5 MB.
   Formulář nejdřív ukáže náhled a ukládá až po potvrzení. Stejný výpis nahraný dvakrát nic
   nepřidá. Chybný řádek zastaví celý soubor a ohlásí se číslem řádku.

3. **Párování**: platba se správným variabilním symbolem a částkou se spáruje sama. Částečná
   platba a přeplatek jsou návrh, který správce potvrdí. Platba se špatným nebo chybějícím
   symbolem zůstane nespárovaná a správce ji přiřadí ručně.
4. **Upomínky**: 3 dny před splatností, 1 den po ní a eskalace 7. den (pravidla jdou změnit pro
   obec nebo skupinu). Eskalaci dostane i pronajímatel.
5. **Rent roll a export**: Portfolio → Rent roll, export CSV a XLSX; účetní kniha nájmu jako
   CSV (`GET /v1/leases/{leaseId}/ledger?format=csv`).

## 5. Co je v pilotu vypnuté

| Co                                             | Jak                                                                                                                                                                                     | Zapnutí                                                          |
| ---------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| AI návrhy (atributy, texty, moderace, shrnutí) | `FEATURE_FLAGS` v `.env.prod`, případně prázdné `LLM_BASE_URL`                                                                                                                          | backoffice → flagy                                               |
| Rizikové skóre nájmu                           | flag `portfolio.risk`, mimo vývoj vypnutý: nic se nepočítá, neukládá ani nezobrazuje                                                                                                    | `FEATURE_FLAGS=portfolio.risk` nebo backoffice; nejdřív Q-RISK-1 |
| Ověření telefonu                               | `PHONE_VERIFICATION=false` (chybí SMS brána): web kartu „Telefon“ ani krok „Ověřený telefon“ neukazuje                                                                                  | po dodání brány                                                  |
| Propojení banky přes open banking              | `BANK_PROVIDER=off` (výchozí v profilu `prod`): web tlačítko „Propojit účet“ neukazuje, API propojení odmítne (`bank_linking_disabled`); účet se přidá podle IBAN a nahrávají se výpisy | po výběru poskytovatele (OQ-21)                                  |

## 6. Zkouška na syntetických datech

Žádná skutečná data: jména jsou vymyšlená, e-maily končí na `example.test`, účet je dokumentační.

    terractl leases synth --count 60 --cutover <první den měsíce> > synt-najmy.csv
    terractl leases import --org "<zkušební organizace>" --csv /dev/stdin --dry-run < synt-najmy.csv
    terractl leases import --org "<zkušební organizace>" --csv /dev/stdin < synt-najmy.csv
    terractl bank synth --org "<zkušební organizace>" --encoding windows-1250 > synt-vypis.csv
    terractl bank import --org "<zkušební organizace>" --account CZ6508000000192000145399 --csv /dev/stdin < synt-vypis.csv

`bank synth` napíše výpis k předpisům běžného měsíce a střídá způsoby placení: správně (4 z 10
nájmů), bez specifického symbolu, špatný variabilní symbol, částečná platba, bez variabilního
symbolu, nezaplaceno, přeplatek; k tomu dvě odchozí platby.

Totéž běží v testech při každém PR: `TestPilotRehearsal` (mock banka), `TestPilotRehearsalCLI`
(příkazy operátora pod běhovou rolí) a `TestSynthStatementThroughImport` (výpis ze souboru).

Zkouška na QA 18. 12. 2026 (60 nájmů, 84 nájemníků, převzetí k 1. 12.; zátěž stroje 5 až 9):

| Krok                             | Výsledek                                                | Čas  |
| -------------------------------- | ------------------------------------------------------- | ---- |
| `leases import --dry-run`        | 60 nájmů v pořádku, nic zapsáno                         | 22 s |
| `leases import`                  | 60 nájmů, 60 předpisů za prosinec, 11 počátečních dluhů | 14 s |
| `bank import --dry-run`          | 74 pohybů, stejný rozpad jako naostro                   | 3 s  |
| `bank import`                    | 72 příchozích: 30 spárováno, 33 návrhů, 9 nespárováno   | 2 s  |
| `bank import` (týž soubor znovu) | 74 duplicit, nic nového                                 | 1 s  |

Samo se spárovalo 30 ze 72 příchozích plateb (42 %): všechny platby se správným variabilním symbolem
a částkou (24) a všechny bez specifického symbolu (6), žádná chybně. 33 plateb (46 %) čeká jako návrh
na potvrzení: 24 se správným symbolem a jinou částkou (částečné platby a přeplatky), 9 podle částky
a data bez použitelného symbolu. 9 plateb (12 %) zůstalo nespárovaných. Syntetický výpis je záměrně
horší než skutečný: správně platí jen polovina nájmů a nájmy s více nájemníky vycházejí na
problémové způsoby placení.

Po importu se spouští životní cyklus každého nájmu (upomínky, prodlužování předpisů). Na QA se 60
startů naráz nevešlo do časového limitu: 42 z nich potřebovalo víc pokusů (až pět) a poslední doběhl
8 minut po importu. Nic se neztratí, jen s kontrolou upomínek počkej, až bude fronta prázdná.

Upomínky a rent roll na QA zkouška neověřila: první upomínka syntetických nájmů vychází až na další
dny a rent roll chce přihlášeného člena organizace. Obojí kryjí testy výše.

## 7. Když se něco pokazí

- **Spark nebo brána modelu neběží**: pilotní cesta model nevolá (`TestLLMOutage`). Import,
  předpisy, párování, upomínky a exporty běží dál; shrnutí portfolia se napíše z pravidel.
- **ClamAV neběží**: nahrání skenu smlouvy nebo přílohy skončí chybou; ostatní funguje.
  `scripts/joda.sh compose prod ps clamav`, `logs clamav`.
- **Temporal neběží**: upomínky a prodlužování předpisů čekají a po startu se doženou. Jeho stav
  je v databázích `temporal` a `temporal_visibility`; při obnově ze zálohy obnov všechny tři
  databáze ze stejného běhu (`infra/nas/README.md` „Backups“).
- **Výpadek, ztráta dat, únik**: `incident.md`, `restore.md`.

## 8. Známá omezení

- Přeplatek nad výši předpisu se po potvrzení nikam nepřipíše a není vidět.
- Platba zaúčtovaná před `cutover_on` se může spárovat sama na první sledovaný měsíc: první výpis
  po importu nahraj až od dne převzetí.
- Import operátorem (`terractl`) nemá v auditu jméno uživatele, jen zdroj `terractl`.
- Import nanečisto ukáže u nájmu bez vlastního variabilního symbolu číslo, které ostrý import
  nepřidělí (nanečisto spotřebuje čísla z řady). Nájemníkům sděl až symbol z ostrého importu.
- Upomínka, jejíž den už minul o víc než 12 hodin, se neposílá. Nájem převzatý po splatnosti
  běžícího měsíce tak za ten měsíc upomínku nedostane; dluh je vidět v rent rollu.
- Sken smlouvy nejde smazat, jen nahradit novějším.
- Účet propojený dřív přes zkušební banku (`BANK_PROVIDER=mock`) zůstane po přepnutí na `off` v seznamu
  na stránce Banka; nesynchronizuje se a nejde smazat. Výpisy nahrávej k účtu přidanému podle IBAN.
- Mobilní aplikace: obrazovka portfolia s vypnutým skóre není vyzkoušená.
