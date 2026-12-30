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
`make deploy-ps`, `make deploy-logs`, or anything through `scripts/joda.sh compose <p> …`
(`exec db psql -U terra`, `logs -f caddy`, `stop`).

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

The first deploy of a stack is a manual step of the owner; an agent prepares, Olin runs it.

1. Create the env file on JODA, `~/deploy/terrareality/infra/nas/.env.<p>` (qa is `.env`), from
   `.env.example`. `scripts/joda.sh init-env <p> [NAME=value ...]` does it from the Mac: it mirrors
   the checkout, writes the file with mode 600, gives every `CHANGE_ME_hex32` its own
   `openssl rand -hex 32`, sets the lines named on the command line (plain values such as
   `TERRA_SUBNET`, the domains, `TERRA_DB_DIR`; passwords are edited in the file, not typed into a
   command) and prints the names that still hold a placeholder. An existing file is never
   overwritten, and `make deploy` refuses a file that still holds `CHANGE_ME` or `example.com`
   (prod also one with an empty `SMTP_ADDR`).
   What the file needs: secrets (`openssl rand -hex 32` each), the five domains,
   `TERRA_DB_DIR`/`TERRA_POOL_DIR` (different for qa and prod; the deploy refuses to start a stack
   whose `TERRA_DB_DIR` equals the other profile's), `TERRA_TAG`, mail (`SMTP_*`; sign-in is by
   e-mail link, so real users need real mail), optionally `LLM_BASE_URL` (AiStack gateway on the
   Spark over LAN, e.g. `http://$SPARK_HOST:8080/v1`), `FEATURE_FLAGS`, `IMGPROXY_URL_TTL`,
   `SESSION_MAX_AGE` (default 2160h), `PHONE_VERIFICATION` (default false), `BANK_PROVIDER`
   (prod profile only: default `off` = statement files, no "link account" button), the app-link values
   `APPLE_TEAM_ID` and `ANDROID_CERT_SHA256` (`docs/runbooks/launch.md` §8).
   prod also needs `COMPOSE_FILE` with `docker-compose.prod.yml` (the deploy refuses prod without
   it), `TEMPORAL_DB_PASSWORD` and `TERRA_SUBNET`.
   api and worker connect as `terra_api` (no superuser, no BYPASSRLS, same as Hetzner); only
   `migrate` uses the owner `terra`. A new data directory gets the roles from the initdb hooks
   (`13-api-role.sh`; prod also `10-temporal.sql` and `11-temporal-password.sh`). On an existing
   data directory the hooks do not run: create `terra_api` once with the SQL in
   `docs/runbooks/deploy.md` §1.4, and for prod the role `temporal` (LOGIN, the password from
   `TEMPORAL_DB_PASSWORD`) with the databases `temporal` and `temporal_visibility` owned by it
   (`scripts/joda.sh compose <p> exec -T db psql -U terra -d postgres ...`), then deploy again.
   Media and image hosts: `IMG_DOMAIN`, `S3_DOMAIN` (Caddy), with `S3_ENDPOINT=$S3_DOMAIN`,
   `IMGPROXY_URL=https://$IMG_DOMAIN` and `CSP_MEDIA_ORIGINS="https://$IMG_DOMAIN https://$S3_DOMAIN"`.
   The api and web reach the bucket through the public `S3_DOMAIN` too (presigned URLs are signed
   for that host). Data go on the pool disk: the dataset and its mount point are in DevConventions
   `shared/infra.md`; the database is its own dataset (`recordsize=16k`, `compression=lz4`,
   `atime=off`). Olin creates datasets (sudo); until then the directories are plain folders on the
   pool. A snap-installed Docker only sees bind mounts under /home, /media and /mnt.
2. The tunnel for this profile (below): the credentials and `config-<p>.yml` go to
   `infra/nas/cloudflared/` on JODA. Two stacks on one box both need the tunnel (ports 80/443
   can only belong to one of them).
3. `make deploy PROFILE=<p>` from the Mac. Every deploy appends a line to `~/deploy/events.jsonl`.
4. Check `https://$API_DOMAIN/healthz`, then `scripts/joda.sh compose <p> ps`: every long-running
   service is `Up`, the one-shots (`migrate`, in prod `temporal-schema`, `temporal-namespace`)
   exited with 0. In prod `clamav` turns `healthy` only after it loaded its signatures.

## Network

Docker's default address pools on JODA are used up: a new compose network without its own range
fails with "all predefined address pools have been fully subnetted". The networks of `terra-staging`
and `terra-dev` exist and stay as they are. prod sets its range in `.env.prod`:

    TERRA_SUBNET=<a free /24>

List the ranges in use on JODA and pick a /24 none of them covers (the convention and the block
to take it from are in DevConventions `shared/infra-pasti.md`):

    docker network ls -q | xargs docker network inspect -f '{{.Name}} {{range .IPAM.Config}}{{.Subnet}} {{end}}'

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
both stacks, so each profile has its own tunnel and config file there. Create the tunnel and one
CNAME per host of the profile, then put its config next to the compose file:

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
like `terra-qa-api.example.com`, not `api.qa.example.com`.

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
