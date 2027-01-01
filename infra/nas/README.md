# Full stack on JODA: profiles qa and prod

Two stacks from one compose file, deployed from the Mac with `make deploy PROFILE=qa` and
`make deploy PROFILE=prod` (`scripts/joda.sh deploy`). Each has its own env file, domains,
Cloudflare Tunnel, data directories and site build. `prod` is the production for now (the pilot
"one property manager with existing leases" runs on it); `infra/hetzner` stays the layout for a
hosted production later (`docs/02-plan.md`, M8).

| profile | compose project | env file | compose files | tunnel config | site build |
|---|---|---|---|---|---|
| `qa` | `terra-staging` (the stack that has run on JODA since October: `terra.ol1n.com`) | `.env` | `docker-compose.yml` + `docker-compose.tunnel.yml` | `cloudflared/config.yml` | `site-dist` |
| `prod` | `terra-prod` | `.env.prod` | the same + `docker-compose.prod.yml` | `cloudflared/config-prod.yml` | `site-dist-prod` |

What `make deploy PROFILE=<p>` does: mirrors the checkout to `~/deploy/terrareality` on JODA
(rsync; `.env*`, `data`, `cloudflared`, site builds and `infra/nas/*.geojson` there are never
touched), builds the Astro site here for the stack's domains and copies it next to the compose
file, then runs `docker compose -p <project> --env-file <env file> up -d --build` there. The
`migrate` service runs goose + River migrations once before api/worker start. Afterwards:
`make deploy-check` (the read-only check below), `make deploy-ps`, `make deploy-logs`, or anything
through `scripts/joda.sh compose <p> …` (`exec db psql -U terra`, `logs -f caddy`, `stop`).

The mirror deletes files on JODA that are not in the checkout. Before a deploy from a new
checkout, `scripts/joda.sh sync-check` lists what it would delete without doing it. Compose files
live in the mirror under `~/deploy`: a snap-installed Docker does not see `/tmp`.

## What prod adds (`docker-compose.prod.yml`)

- **Temporal on PostgreSQL.** qa runs the single-binary dev server on SQLite (throwaway workflow
  state). prod runs `temporalio/server` on the stack's own PostgreSQL (databases `temporal` and
  `temporal_visibility`, role `temporal`), so reminders and lease lifecycles survive a restart
  and are part of the database backup. `temporal-schema` creates or updates the schema on every
  deploy, `temporal-namespace` registers the namespace `default`; both are one-shots.
- **ClamAV** for uploads (`CLAMAV_ADDR`): lease scans, photos, message attachments. The api fails
  closed: while clamd is loading its signatures after a start, uploads are refused; everything
  else works. Signatures are kept in the volume `clamav_db` and updated by freshclam.
- **A bigger database**: 1 GB limit, `shared_buffers=256MB`, `effective_cache_size=1GB`,
  `max_connections=120` (the api, the worker and Temporal's pools).
- **HSTS** on api responses.
- **Its own network range** (`TERRA_SUBNET`, below).

`APP_ENV` stays `staging` in both profiles: `prod` in the api's configuration demands live Stripe,
Revolut and bank providers, which the pilot does not have. Until then the differences that
matter are set explicitly (HSTS here; the mock sign-in is refused outside dev anyway).

## First deploy of a profile

The first deploy of a stack is a manual step of the owner; an agent prepares, Olin runs it. Four
commands from the Mac, in this order (the pilot runbook has them with the values to pass):

1. **Env file**: `scripts/joda.sh init-env <p> [NAME=value ...]` creates
   `~/deploy/terrareality/infra/nas/.env.<p>` on JODA (qa is `.env`) from `.env.example`: it mirrors
   the checkout, writes the file with mode 600, gives every `CHANGE_ME_hex32` its own
   `openssl rand -hex 32`, sets the lines named on the command line and prints the names that
   still hold a placeholder. Plain values only (`TERRA_SUBNET`, `TERRA_DOMAIN`, `TERRA_DB_DIR`,
   `SMTP_ADDR`); a password is edited in the file, not typed into a command. Run again with more
   `NAME=value`, it fills lines that are empty or still a placeholder and never changes a value
   that is set, so the domain or the mail relay can be decided later.
   What the file needs: the five hosts (set `TERRA_DOMAIN`, the names derive from it),
   `TERRA_DB_DIR`/`TERRA_POOL_DIR` (different for qa and prod; the deploy refuses to start a stack
   whose `TERRA_DB_DIR` equals the other profile's), `TERRA_TAG`; optionally mail (`SMTP_*`, below),
   `LLM_BASE_URL` (AiStack gateway on the Spark over LAN, e.g. `http://$SPARK_HOST:8080/v1`),
   `FEATURE_FLAGS`, `IMGPROXY_URL_TTL`, `SESSION_MAX_AGE` (default 2160h), `PHONE_VERIFICATION`
   (default false), `BANK_PROVIDER` (prod profile only: default `off` = statement files, no "link
   account" button), the app-link values `APPLE_TEAM_ID` and `ANDROID_CERT_SHA256`
   (`docs/runbooks/launch.md` §8). prod also needs `COMPOSE_FILE` with `docker-compose.prod.yml`
   (the example has it), `TEMPORAL_DB_PASSWORD` (generated) and `TERRA_SUBNET`.
   Data go on the pool disk: the dataset and its mount point are in DevConventions
   `shared/infra.md`; the database is its own dataset (`recordsize=16k`, `compression=lz4`,
   `atime=off`). Olin creates datasets (sudo); without them the deploy creates the directories as
   plain folders on the pool. A snap-installed Docker only sees bind mounts under /home, /media
   and /mnt.
2. **Tunnel**: `scripts/joda.sh tunnel <p>` ("Behind a Cloudflare Tunnel" below). Two stacks on one
   box both need one (ports 80/443 can only belong to one of them).
3. **Deploy**: `make deploy PROFILE=<p>`. It refuses a file that still holds `CHANGE_ME` or
   `example.com`, a `TERRA_SUBNET` another network on JODA already has, and a stack without its
   tunnel config, all before it builds anything. Every deploy appends a line to
   `~/deploy/events.jsonl`. On an empty data directory `up` then stays at
   `Container ...-db-1  Waiting`: initdb and its hooks take minutes while the box is busy starting
   everything else, and `migrate`, `backup` and `temporal-schema` wait for a healthy db. The health
   check gives it 20 minutes (`start_period`) before a failed probe counts; `docker logs
   terra-<p>-db-1` shows where it is.
4. **Check**: `scripts/joda.sh check <p>` (`make deploy-check PROFILE=<p>`). Read-only, exit 1 when
   something is wrong. It waits up to two minutes for `/healthz`, so it can follow the deploy at
   once (`make deploy PROFILE=<p> && scripts/joda.sh check <p>`). What it looks at: every service
   runs and the one-shots (`migrate`, in prod `temporal-schema`, `temporal-namespace`) exited
   with 0, the schema is the last migration, api and worker are
   connected as `terra_api`, `terractl` works in the api container, each database has a dump
   younger than 26 hours, no container is near its memory limit, no error in the api and worker
   logs of the last 15 minutes, the mail relay speaks TLS (or the note that mail is off), in prod
   the Temporal databases, the network range and HSTS; then `/healthz` and the five hosts through
   the tunnel. In prod `clamav` passes its health check only after it loaded its signatures
   (minutes): the check says so in a note.

**Mail.** With an empty `SMTP_ADDR` the stack starts and runs: an e-mail is only logged (template,
subject, masked recipient, not the text), the api and the worker say so in a `config:` warning at
start, and `init-env`, the deploy and the check repeat it. That is enough for a first deploy and
for looking at the stack. Invitations, sign-in links, e-mail verification and reminders are
e-mails, so nobody can be invited or sign in by link until `SMTP_ADDR`, `SMTP_USERNAME`
(`init-env <p> SMTP_ADDR=host:port SMTP_USERNAME=...`) and `SMTP_PASSWORD` (in the file) are set
and the stack is deployed again. The relay must offer STARTTLS (587) or SMTPS (465).

**Database roles.** api and worker connect as `terra_api` (no superuser, no BYPASSRLS, same as
Hetzner); only `migrate` uses the owner `terra`. A new data directory gets the roles from the
initdb hooks (`13-api-role.sh`; prod also `10-temporal.sql` and `11-temporal-password.sh`). On an
existing data directory the hooks do not run: create `terra_api` once with the SQL in
`docs/runbooks/deploy.md` §1.4, and for prod the role `temporal` (LOGIN, the password from
`TEMPORAL_DB_PASSWORD`) with the databases `temporal` and `temporal_visibility` owned by it
(`scripts/joda.sh compose <p> exec -T db psql -U terra -d postgres ...`), then deploy again.

**Media and image hosts.** `IMG_DOMAIN` and `S3_DOMAIN` (Caddy), with `S3_ENDPOINT=$S3_DOMAIN`,
`IMGPROXY_URL=https://$IMG_DOMAIN` and `CSP_MEDIA_ORIGINS="https://$IMG_DOMAIN https://$S3_DOMAIN"`
(the example derives them). The api and web reach the bucket through the public `S3_DOMAIN` too
(presigned URLs are signed for that host).

## Network

Docker's default address pools on JODA are used up: a new compose network without its own range
fails with "all predefined address pools have been fully subnetted". The networks of `terra-staging`
and `terra-dev` exist and stay as they are. prod sets its range in `.env.prod`:

    TERRA_SUBNET=<a free /24>

List the ranges in use on JODA and pick a /24 none of them covers (the convention and the block
to take it from are in DevConventions `shared/infra-pasti.md`):

    docker network ls -q | xargs docker network inspect -f '{{.Name}} {{range .IPAM.Config}}{{.Subnet}} {{end}}'

Stacks take their range themselves, so one that was free last week may be gone: the deploy
refuses a `TERRA_SUBNET` that another network on JODA has, before it builds anything.

The api trusts `X-Forwarded-For` from the private Docker block (`TRUSTED_PROXIES` in
`docker-compose.yml`); a range outside it needs that value changed too.

## Memory

JODA has 2 cores and 16 GB of RAM, shared with other projects. Every service has a `mem_limit`
and rotated logs (10 MB × 3). Limits in MiB:

| service | qa | prod |
|---|---|---|
| caddy | 128 | 128 |
| db | 512 | 1024 |
| api | 256 | 256 |
| worker | 384 | 384 |
| web | 256 | 256 |
| vision | 192 | 192 |
| temporal | 384 (dev server, SQLite) | 768 (server on PostgreSQL) |
| centrifugo | 128 | 128 |
| s3 | 384 | 384 |
| imgproxy | 384 | 384 |
| backup | 128 | 256 |
| clamav | not run | 2048 (one core) |
| cloudflared | 64 | 64 |
| **sum** | **3200** | **6272** |

The one-shots (`migrate`, `temporal-schema`, `temporal-namespace`) have 256 MiB each and run only
during a deploy. Both stacks fit next to `terra-dev` at the same time; the earlier rule "one full
stack at a time" belonged to the 3.8 GB box and no longer applies. To free memory anyway:
`scripts/joda.sh compose <p> stop` (data stay on disk).

Two cores are the tighter limit. Keep heavy jobs out of the hours the pilot is used: image builds
(a deploy builds four images on JODA), the RÚIAN import, restore drills. ClamAV is limited to one
core; it peaks while it loads signatures (start, daily update).

Slow build on JODA: build the images elsewhere instead (the Dockerfiles cross-compile):
`docker buildx build --platform linux/amd64 -t terra/api:<TERRA_TAG> --load services/api` (likewise
`terra/web` from the repo root with `-f apps/web/Dockerfile`, `terra/vision`, `terra/postgres` from
`infra/dev/postgres`), then `docker save ... | ssh joda docker load` and deploy.

## Pilot

For the pilot the stack runs without AI suggestions: `LLM_BASE_URL=` empty or
`FEATURE_FLAGS=-ai.attributes,-ai.text,-ai.vision,-ai.moderation,-ai.applications` (the example
has it). The lease risk score is behind the flag `portfolio.risk`, which is off outside dev:
nothing is computed, stored or shown until `FEATURE_FLAGS=portfolio.risk` or the backoffice
switches it on. Flags switched in the backoffice win over the env value.

## Behind a Cloudflare Tunnel (no open ports)

`.env.<p>` has `COMPOSE_FILE` with `docker-compose.tunnel.yml`, `SITE_SCHEME=http://` and
`CLOUDFLARED_CONFIG=config-<p>.yml` (the example does). The `cloudflared/` directory is shared by
both stacks, so each profile has its own tunnel and config file there.

`scripts/joda.sh tunnel <p>` sets it up from the hosts in the env file (`--dry-run` only prints
them): it creates the tunnel `terra-<p>` unless one of that name exists, points the five hosts at
it and writes the credentials and `config-<p>.yml` into `infra/nas/cloudflared` on JODA. A stack
whose config file exists is left alone (qa: `config.yml`). It uses the `cloudflared` login on
JODA (`~/.cloudflared/cert.pem`), which belongs to one zone: hosts under another domain need
`cloudflared tunnel login` for that zone first. Creating a tunnel and DNS records is the owner's
step. What it runs on JODA, in `infra/nas`:

    cloudflared tunnel create terra-<p>
    # An existing ~/.cloudflared/config.yml with `tunnel:` wins over the argument: pass an empty config.
    echo '{}' > /tmp/cf-empty.yml
    for h in $APP_DOMAIN $API_DOMAIN $SITE_DOMAIN $IMG_DOMAIN $S3_DOMAIN; do
      cloudflared --config /tmp/cf-empty.yml tunnel route dns --overwrite-dns <tunnel-id> $h
    done
    mkdir -p cloudflared && cp ~/.cloudflared/<tunnel-id>.json cloudflared/

`cloudflared/config-<p>.yml` sends every host to that stack's Caddy (each stack has its own
compose network, so `caddy` resolves to the right one):

    tunnel: <tunnel-id>
    credentials-file: /etc/cloudflared/<tunnel-id>.json
    ingress:
      - service: http://caddy:80

Cloudflare's free certificate covers one level of subdomains only (`*.example.com`), so use names
like `terra-qa-api.example.com`, not `api.qa.example.com`. To take a stack off the internet, stop
its `cloudflared` service; the tunnel and the records stay.

## Renaming the hosts

A stack that runs can move to other host names (one level under the zone, see above):

    scripts/joda.sh hosts <p> APP_DOMAIN=<new> API_DOMAIN=<new> SITE_DOMAIN=<new> IMG_DOMAIN=<new> S3_DOMAIN=<new> --dry-run
    scripts/joda.sh hosts <p> APP_DOMAIN=<new> API_DOMAIN=<new> SITE_DOMAIN=<new> IMG_DOMAIN=<new> S3_DOMAIN=<new>
    make deploy PROFILE=<p> && scripts/joda.sh check <p>

`hosts` takes any of the five names. On JODA it points the new names at the stack's tunnel (a
CNAME each; an existing record of that name is replaced, the records of the former names stay),
writes them into `.env.<p>` and keeps each former name as `OLD_APP_DOMAIN`, `OLD_API_DOMAIN`,
`OLD_SITE_DOMAIN`, `OLD_IMG_DOMAIN` or `OLD_S3_DOMAIN`. It prints host names only, restarts
nothing and can be run again; DNS is the owner's step, so the owner runs it. A stack without a
tunnel gets the env file changed and a note that the records are yours to set.

Everything that carries a host name is derived from those five lines when the stack is deployed:
the origins the web server, the api (CORS, sign-in redirects) and Centrifugo accept, the CSP, the
links in e-mails (`WEB_BASE_URL`, the app host), the address presigned media URLs are signed for
(`S3_ENDPOINT`) and the static site, which is built again with the new api and app addresses.
Nothing is baked into an image. A value written by hand that still holds a former name is listed
by `hosts`.

Caddy answers a former name with a redirect (307) to the same path and query on the new one, so a
link in an e-mail that was already sent still opens; `check` asks every former name for it.
Cookies and browser notifications belong to a host: everybody signs in again on the new app host
and allows notifications there again, and a media link signed for the former S3 host is refused
(pages get fresh ones). Mobile builds carry the api address
(`vars.API_URL` in CI) and need a new build. When the transition is over, remove the `OLD_*`
lines from `.env.<p>`, deploy, and delete the old DNS records.

## Rotating the Temporal password

    scripts/joda.sh rotate-temporal-password prod

makes a new password for the PostgreSQL role `temporal` on JODA and never shows it: the value is
not in the output, not in an argument of a process and not in the database log. Order: `ALTER
ROLE`, a sign-in with the new value, `.env.prod`, Temporal started again with it (Temporal is
away for a minute or two; reminders wait and catch up). When a step fails, the role, the file and
Temporal go back to the former value and the command ends with 1. The `db` container and the two
Temporal one-shots still carry the former value in their environment (`docker inspect` shows
it) until the next `make deploy PROFILE=prod` recreates them, so deploy after a rotation.

## Backups

The `backup` service writes `pg_dump -Fc` to `$TERRA_POOL_DIR/backups` once a day
(`<database>-<UTC time>.dump`) and keeps `BACKUP_KEEP_DAYS` (14): the database `terra`, in prod
also `temporal` and `temporal_visibility`. The media bucket lives on the same disk; copy both off
JODA for a real second copy. Restore into a scratch database
(`scripts/joda.sh compose <p> exec -T db ...`):

    createdb -U terra terra_restore
    pg_restore -U terra -d terra_restore --no-owner < $TERRA_POOL_DIR/backups/<file>.dump

Why prod dumps Temporal too: the lifecycle of a lease (reminders, extending the schedule, ending
the lease) is a set of timers in Temporal, started once when the lease is signed or imported.
Nothing starts it again if only `terra` is restored, so restore the three dumps of the same run
together. qa keeps Temporal on SQLite under `TERRA_DB_DIR/temporal`, outside the dumps.

Differences from the Hetzner layout, accepted here: PostgreSQL has no TLS (same Docker network)
and no pgBackRest (daily `pg_dump` instead), media on SeaweedFS instead of Hetzner Object Storage;
qa also has Temporal on SQLite and no ClamAV. Caddy sets the same header baseline and access-log
redaction plus `X-Robots-Tag: noindex`, and answers 404 on `/dev/*` (mock IdP, dev bank), so
`MOCK_IDP` cannot be used from the internet.
