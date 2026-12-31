# ROADMAP — terrareality

Platforma pro pronájem nemovitostí (inzeráty, leasing, platby, riziko, backoffice): Go API + SvelteKit web + Flutter mobil + vision služba.

Rozdíl mezi plánem a skutečným stavem k **31. 12. 2026**, ověřeno proti hlavní větvi repa. Co z repa ověřit nejde, je označené „neověřeno“.

## Stav

- Stav: aktivní (pilot „jeden správce, existující nájmy“)
- Poslední commit 2026-12-31
- Sdílené balíčky: žádné; chybí Ol1n Pass, telemetrie, žádost o hodnocení

## Zbývá

- [ ] Pilot: první nasazení profilu `prod` (ruční krok vlastníka), zkouška obnovy ze zálohy, kopie záloh mimo JODU, SMS brána (`PLAN.md` „Kde pokračovat (pilot)“, `infra/nas/README.md`)
- [ ] Právní podklady: zpracovatelská smlouva se správcem před importem reálných dat, revize šablon a právních textů, Q-RISK-1/Q-AI-1 (`PLAN.md` „Otevřené body“, `docs/legal-questions.md`)
- [ ] Launch: ukázkové inzeráty, onboarding majitele, runbook `docs/runbooks/launch.md` (účty, DNS, secrets, WireGuard), reálné FCM čeká na OQ-14 (`PLAN.md` „Kde pokračovat (launch)“)
- [ ] Testování s lidmi T0: staging na Hetzneru, PostHog analytika, tlačítko zpětné vazby, registrace jen na pozvánku, build pro testery, triáž (`docs/04-user-testing.md`; 10 nezaškrtnutých bodů, T0 zatím neimplementováno)
- [ ] Produktová rozhodnutí OQ-19..38 (Bank iD SIGN, open banking poskytovatel, poměrná část nájmu, úroky z prodlení, kalibrace rizika aj.) (`docs/open-questions.md`)
- [ ] Technický dluh: CI na `main` červené od 1. 12. (mobile analyze, security) – neověřeno, zda po #51 a pilotních PR už zelené; flaky E2E skupinového chatu (`PLAN.md`)

## Údržba

Po milníku odškrtni hotové, doplň nové a oprav datum. Podrobnosti patří do plánů, tady je jen výtah.
