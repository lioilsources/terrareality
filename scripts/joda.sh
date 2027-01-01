#!/usr/bin/env bash
# Docker runs on JODA, not on the Mac. Everything that needs it goes through here:
#   joda.sh dev <compose args>     dependencies for `make dev` (project terra-dev, infra/dev, LAN ports)
#   joda.sh deploy qa|prod         full stack from infra/nas: qa = the terra-staging project that
#                                  already runs on JODA (its .env), prod = terra-prod (.env.prod)
#   joda.sh compose qa|prod <args> docker compose of that stack (ps, logs -f api, exec db psql ...)
#   joda.sh init-env qa|prod [NAME=value ...]
#                                  create the stack's env file on JODA from .env.example with fresh
#                                  secrets and the given values; on an existing file only fill
#                                  empty lines and placeholders; list the names still unfinished
#   joda.sh tunnel qa|prod [--dry-run]
#                                  the stack's Cloudflare Tunnel from the hosts in its env file:
#                                  tunnel terra-<profile>, one CNAME per host, credentials and
#                                  config in infra/nas/cloudflared (the owner runs it once)
#   joda.sh hosts qa|prod NAME=host ... [--dry-run]
#                                  rename hosts of a running stack (APP_DOMAIN, API_DOMAIN,
#                                  SITE_DOMAIN, IMG_DOMAIN, S3_DOMAIN): CNAME to the stack's tunnel,
#                                  env file, former names kept as redirects (the owner runs it)
#   joda.sh rotate-temporal-password prod
#                                  a new password of the role `temporal`, made on JODA and never
#                                  printed: role, env file, Temporal; back to the former on failure
#   joda.sh check qa|prod          read-only look at a deployed stack: containers, schema, roles,
#                                  backups, mail, public hosts; exit 1 when something is wrong
#   joda.sh images                 build terra/{api,web,vision} on JODA
#   joda.sh restore-test           scripts/restore-test.sh on JODA
#   joda.sh sync                   only mirror the checkout
#   joda.sh sync-check             list what the mirror would delete on JODA, changing nothing
# The checkout is mirrored to ~/deploy/terrareality with rsync. Secrets (.env.*), data, tunnel
# credentials and site builds exist only on JODA and are never deleted by the mirror.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
JODA=${JODA:-joda}
DIR=deploy/terrareality

# No git, no build output, no mobile app, nothing that lives only on JODA. Excluded paths are not
# deleted on the receiver (rsync --delete leaves excluded files alone): env files, data, tunnel
# credentials, site builds and the RÚIAN extracts (*.geojson) an operator put next to the compose
# file. `joda.sh sync-check` lists what a sync would delete there without doing it.
sync() {
  rsync -a --delete "$@" \
    --include '.env.example' --exclude '.env' --exclude '.env.*' \
    --exclude .git --exclude node_modules --exclude .venv --exclude .svelte-kit --exclude .astro \
    --exclude dist --exclude build --exclude __pycache__ --exclude '*.pyc' \
    --exclude /apps/mobile --exclude /docs --exclude /services/api/bin \
    --exclude test-results --exclude playwright-report \
    --exclude /infra/dev/data --exclude /infra/nas/data --exclude /infra/nas/cloudflared \
    --exclude '/infra/nas/site-dist*' --exclude '/infra/nas/*.geojson' \
    "$ROOT"/ "$JODA":$DIR/
}

# Dry run of the mirror: only the deletions (files that exist on JODA and not in the checkout).
sync_check() {
  sync --dry-run --itemize-changes | grep '^\*deleting' || echo "the mirror would delete nothing on $JODA"
}

# A terminal here gets one there (psql, logs -f). Plain strings, not arrays: an empty array
# trips `set -u` in the macOS bash 3.2.
tty_flag() { if [ -t 0 ] && [ -t 1 ]; then echo -t; fi; }

# Runs a command in the mirrored checkout.
remote() {
  # shellcheck disable=SC2046
  ssh $(tty_flag) "$JODA" "cd $DIR && $(printf '%q ' "$@")"
}

# The full stacks (infra/nas). qa is the stack that has run on JODA as terra-staging since
# October, with its .env, cloudflared/config.yml and site-dist; prod gets suffixed files.
stack() {
  case ${1:-} in
    qa)   PROJECT=terra-staging; ENVF=.env;      SITE=site-dist ;;
    prod) PROJECT=terra-prod;    ENVF=.env.prod; SITE=site-dist-prod ;;
    *) echo "profile must be qa or prod, got '${1:-}'" >&2; exit 2 ;;
  esac
}

# One line per action in ~/deploy/events.jsonl on JODA (DevConventions infra-architektura.md),
# same keys as the other projects there.
event() {
  local json
  json=$(printf '{"ts":"%s","project":"terrareality","action":"%s","who":"%s@%s","commit":"%s"}' \
    "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$1" "$USER" "$(hostname -s)" "$(git -C "$ROOT" rev-parse --short HEAD)")
  ssh "$JODA" "mkdir -p ~/deploy && printf '%s\n' $(printf %q "$json") >> ~/deploy/events.jsonl"
}

# Ports only on JODA's LAN address; data on the pool dataset once Olin created it (DevConventions
# shared/infra.md: /home/oli/pool-terra), under the mirror until then.
# PostgreSQL is published on DEPS_DB_PORT (.env; 5439 unless set): 5435, the compose default, is
# taken by another stack on JODA.
dev() {
  local db_port=${DEPS_DB_PORT:-5439}
  case $db_port in ''|*[!0-9]*) echo "DEPS_DB_PORT must be a port number, got '$db_port'" >&2; exit 2 ;; esac
  ssh "$JODA" "mkdir -p $DIR/infra"
  rsync -a --delete --exclude data "$ROOT"/infra/dev/ "$JODA":$DIR/infra/dev/
  ssh "$JODA" "TERRA_DEV_DB_PORT=$db_port" bash -s -- "$@" <<'REMOTE'
set -euo pipefail
cd ~/deploy/terrareality
if [ -d "$HOME/pool-terra" ]; then
  data=$HOME/pool-terra/dev
else
  data=$PWD/infra/dev/data
  echo "dataset pool/terra is not mounted at $HOME/pool-terra: dev data stays in $data" >&2
fi
DEPS_BIND=$(hostname -I | cut -d' ' -f1) TERRA_DEV_DIR=$data TERRA_DEV_DB_PORT=$TERRA_DEV_DB_PORT \
  docker compose -p terra-dev -f infra/dev/docker-compose.yml "$@"
REMOTE
  [ "${1:-}" = up ] && event "dev up" || true
}

# docker compose of one full stack: its env file provides COMPOSE_FILE (tunnel) and the values.
compose() {
  local p=$1; shift
  stack "$p"
  # shellcheck disable=SC2046
  ssh $(tty_flag) "$JODA" "cd $DIR/infra/nas && set -a && . ./$ENVF && set +a \
    && SITE_DIST=./$SITE docker compose -p $PROJECT --env-file $ENVF $(printf '%q ' "$@")"
}

# What makes an env file unfinished: a placeholder left from .env.example.
UNFINISHED='^[A-Z_0-9]+=.*(CHANGE_ME|example\.com)'

# A stack without a mail relay runs (the first deploy of prod does), but nobody gets its mail.
mail_note() {
  if ! ssh "$JODA" "grep -qE '^SMTP_ADDR=.+' $DIR/infra/nas/$ENVF"; then
    echo "note: SMTP_ADDR is empty in $ENVF: e-mails are only logged, nobody can be invited or sign in by link"
  fi
}

deploy() {
  local p=$1
  stack "$p"
  sync
  if ! ssh "$JODA" "test -f $DIR/infra/nas/$ENVF"; then
    echo "missing ~/$DIR/infra/nas/$ENVF on $JODA: start from infra/nas/.env.example (infra/nas/README.md)" >&2
    exit 1
  fi
  # A file `init-env` created and nobody finished must not start a stack.
  local left
  left=$(ssh "$JODA" "grep -E $(printf %q "$UNFINISHED") $DIR/infra/nas/$ENVF | cut -d= -f1 | tr '\n' ' '" || true)
  if [ -n "$left" ]; then
    echo "$ENVF on $JODA is not finished, fill in: $left" >&2
    exit 1
  fi
  # The site is built here (Node) for this stack's domains and copied next to the compose file.
  local app api
  read -r app api < <(ssh "$JODA" "set -a; . $DIR/infra/nas/$ENVF; set +a; echo \"\$APP_DOMAIN \$API_DOMAIN\"")
  [ -n "$app" ] && [ -n "$api" ] || { echo "APP_DOMAIN / API_DOMAIN missing in $ENVF" >&2; exit 1; }
  local site_env=
  [ "$p" = prod ] && site_env=SITE_ENV=production
  # shellcheck disable=SC2086
  (cd "$ROOT" && env API_URL="https://$api" PUBLIC_APP_URL="https://$app" $site_env npm run build -w site)
  rsync -a --delete "$ROOT"/apps/site/dist/ "$JODA":$DIR/infra/nas/$SITE/
  ssh "$JODA" bash -s -- "$PROJECT" "$ENVF" "$SITE" <<'REMOTE'
set -euo pipefail
project=$1 envf=$2 site=$3
cd ~/deploy/terrareality/infra/nas
# Both stacks on one box must keep their data apart.
for other in .env .env.prod; do
  [ "$other" = "$envf" ] || [ ! -f "$other" ] && continue
  mine=$(set -a; . "./$envf"; echo "${TERRA_DB_DIR:-./data}")
  theirs=$(set -a; . "./$other"; echo "${TERRA_DB_DIR:-./data}")
  [ "$mine" != "$theirs" ] || { echo "TERRA_DB_DIR is '$mine' in both $envf and $other" >&2; exit 1; }
done
set -a; . "./$envf"; set +a
# prod runs with docker-compose.prod.yml: Temporal on PostgreSQL, ClamAV, its own network range
# (without TERRA_SUBNET a new network fails on JODA: Docker's default address pools are used up).
if [ "$project" = terra-prod ]; then
  case ":${COMPOSE_FILE:-}:" in
    *:docker-compose.prod.yml:*) ;;
    *) echo "COMPOSE_FILE in $envf must include docker-compose.prod.yml (infra/nas/.env.example)" >&2; exit 1 ;;
  esac
fi
# What would fail only after the images are built (half an hour on this box) is checked first.
# The range of a network that does not exist yet must be free: stacks take their /24 themselves.
if [ -n "${TERRA_SUBNET:-}" ] && ! docker network inspect "${project}_default" </dev/null >/dev/null 2>&1; then
  taken=$(docker network ls -q </dev/null | xargs docker network inspect -f '{{.Name}} {{range .IPAM.Config}}{{.Subnet}} {{end}}' \
    | awk -v s="$TERRA_SUBNET" '{for (i = 2; i <= NF; i++) if ($i == s) print $1}')
  [ -z "$taken" ] || { echo "TERRA_SUBNET=$TERRA_SUBNET is the range of the network $taken: set a free /24 in $envf (README \"Network\")" >&2; exit 1; }
fi
# The tunnel overlay runs cloudflared with this stack's config: without the file it only restarts.
case ":${COMPOSE_FILE:-}:" in
  *:docker-compose.tunnel.yml:*)
    cfg=cloudflared/${CLOUDFLARED_CONFIG:-config.yml}
    [ -f "$cfg" ] || { echo "missing infra/nas/$cfg: set up the tunnel first (scripts/joda.sh tunnel, README \"Behind a Cloudflare Tunnel\")" >&2; exit 1; } ;;
esac
# A former name (OLD_*_DOMAIN, scripts/joda.sh hosts) that is also a current one would be two
# sites with one address: Caddy does not start with that.
twice=$(printf '%s\n' "${APP_DOMAIN:-}" "${API_DOMAIN:-}" "${SITE_DOMAIN:-}" "${IMG_DOMAIN:-}" "${S3_DOMAIN:-}" \
  "${OLD_APP_DOMAIN:-}" "${OLD_API_DOMAIN:-}" "${OLD_SITE_DOMAIN:-}" "${OLD_IMG_DOMAIN:-}" "${OLD_S3_DOMAIN:-}" \
  | sort | uniq -d | tr -s '\n' ' ')
twice=${twice# }
[ -z "$twice" ] || { echo "$envf uses a host name twice: $twice(a former name must differ from every current one)" >&2; exit 1; }
# Docker creates a missing bind-mount source as root, and the dumps are written by BACKUP_UID.
if [ -n "${TERRA_DB_DIR:-}" ]; then mkdir -p "$TERRA_DB_DIR"; fi
if [ -n "${TERRA_POOL_DIR:-}" ]; then mkdir -p "$TERRA_POOL_DIR/media" "$TERRA_POOL_DIR/backups"; fi
export SITE_DIST=./$site
docker compose -p "$project" --env-file "$envf" up -d --build --remove-orphans
docker compose -p "$project" --env-file "$envf" ps --format 'table {{.Name}}\t{{.Status}}'
REMOTE
  event "deploy $p ($PROJECT)"
  echo "deployed $PROJECT: https://$api/healthz (scripts/joda.sh check $p looks at the rest)"
  mail_note
}

# The env file of a stack exists only on JODA. This creates it once from .env.example: every
# CHANGE_ME_hex32 placeholder gets its own `openssl rand -hex 32`, and NAME=value arguments replace
# the lines of those names (plain values only: ranges, domains, paths; a password belongs in the
# file, not in a command line). On an existing file the arguments only fill lines that are empty
# or still a placeholder, so a value decided later (the domain, the mail relay) needs no editor
# and nothing that is set can be overwritten. Values are never printed: the output is the names
# of the variables that still hold a placeholder, and whether the stack has a mail relay.
init_env() {
  local p=$1; shift
  stack "$p"
  local kv
  for kv in "$@"; do
    if ! [[ $kv =~ ^[A-Z][A-Z0-9_]*=[A-Za-z0-9._:/@-]+$ ]]; then
      echo "init-env takes NAME=value with a plain value, got '${kv%%=*}=...'" >&2; exit 2
    fi
  done
  sync
  ssh "$JODA" "bash -s -- $(printf '%q ' "$ENVF" "$UNFINISHED" "$@")" <<'REMOTE'
set -euo pipefail
envf=$1 unfinished=$2; shift 2
cd ~/deploy/terrareality/infra/nas
umask 077
if [ -e "$envf" ]; then
  # An existing file keeps every value that is set. A given NAME=value only fills a line that is
  # empty or still a placeholder (or adds a missing one): the domain or the relay decided later.
  filled= kept=
  for kv in "$@"; do
    name=${kv%%=*}
    cur=$(grep -m1 -E "^$name=" "$envf" || true)
    if [ -z "$cur" ]; then
      printf '%s\n' "$kv" >> "$envf"
      filled="$filled $name"
    elif [ "$cur" = "$name=" ] || printf '%s\n' "$cur" | grep -qE "$unfinished"; then
      awk -v n="$name=" -v kv="$kv" 'index($0, n) == 1 && !done { print kv; done = 1; next } { print }' "$envf" > "$envf.new"
      mv "$envf.new" "$envf"
      filled="$filled $name"
    else
      kept="$kept $name"
    fi
  done
  chmod 600 "$envf"
  echo "$envf exists on $(hostname), values that are set stay as they are"
  [ -z "$filled" ] || echo "filled in:$filled"
  [ -z "$kept" ] || echo "already set, not changed:$kept"
else
  while IFS= read -r line; do
    name=${line%%=*}
    given=
    for kv in "$@"; do
      if [ "${kv%%=*}" = "$name" ]; then given=$kv; fi
    done
    if [ -n "$given" ]; then
      printf '%s\n' "$given"
    else
      case $line in
        *=CHANGE_ME_hex32*) printf '%s=%s\n' "$name" "$(openssl rand -hex 32)" ;;
        *) printf '%s\n' "$line" ;;
      esac
    fi
  done < .env.example > "$envf.new"
  mv "$envf.new" "$envf"
  chmod 600 "$envf"
  echo "created $envf (mode 600) with fresh secrets"
fi
left=$(grep -E "$unfinished" "$envf" | cut -d= -f1 | tr '\n' ' ' || true)
if [ -n "$left" ]; then
  echo "still to fill in: $left"
else
  echo "nothing left to fill in $envf"
fi
grep -qE '^SMTP_ADDR=.+' "$envf" \
  || echo "mail is off (SMTP_ADDR is empty): the stack runs, but fill in SMTP_* before the first user is invited"
REMOTE
}

# The Cloudflare Tunnel of a stack, set up from the hosts in its env file so they are written in
# one place only: creates the tunnel terra-<profile> unless it exists, points the five hosts at it
# (CNAME), and puts the credentials and config-<profile>.yml into infra/nas/cloudflared. It uses
# the cloudflared login on JODA (~/.cloudflared/cert.pem, one zone per login), so the owner runs
# it. A stack whose config file exists is left alone. --dry-run prints what it would do.
tunnel() {
  local p=$1 dry=${2:-}
  stack "$p"
  case $dry in ''|--dry-run) ;; *) echo "tunnel takes only --dry-run, got '$dry'" >&2; exit 2 ;; esac
  ssh "$JODA" "bash -s -- $(printf '%q ' "$p" "$ENVF" "$dry")" <<'REMOTE'
set -euo pipefail
p=$1 envf=$2 dry=${3:-}
cd ~/deploy/terrareality/infra/nas
[ -f "$envf" ] || { echo "missing $envf on $(hostname): scripts/joda.sh init-env $p first" >&2; exit 1; }
set -a; . "./$envf"; set +a
name=terra-$p
cfg=cloudflared/${CLOUDFLARED_CONFIG:-config.yml}
# shellcheck disable=SC2086
set -- ${APP_DOMAIN:-} ${API_DOMAIN:-} ${SITE_DOMAIN:-} ${IMG_DOMAIN:-} ${S3_DOMAIN:-}
[ $# -eq 5 ] || { echo "$envf must set APP_DOMAIN, API_DOMAIN, SITE_DOMAIN, IMG_DOMAIN and S3_DOMAIN" >&2; exit 1; }
for h in "$@"; do
  case $h in
    *example.com|*CHANGE_ME*) echo "$h is a placeholder: set the hosts in $envf first" >&2; exit 1 ;;
  esac
done
if [ -e "$cfg" ]; then
  echo "infra/nas/$cfg exists on $(hostname): this stack has its tunnel (move the file away to set it up again)"
  exit 0
fi
if [ -n "$dry" ]; then
  echo "would create the tunnel $name unless it exists, point these hosts at it: $*"
  echo "and write infra/nas/$cfg with the tunnel's credentials next to it"
  exit 0
fi
command -v cloudflared >/dev/null || { echo "cloudflared is not installed on $(hostname)" >&2; exit 1; }
[ -f ~/.cloudflared/cert.pem ] || { echo "no ~/.cloudflared/cert.pem on $(hostname): cloudflared tunnel login first" >&2; exit 1; }
# An existing ~/.cloudflared/config.yml with `tunnel:` would win over the arguments.
empty=$(mktemp --suffix .yml)
trap 'rm -f "$empty"' EXIT
echo '{}' > "$empty"
# This script arrives on stdin, so no command may read it. `list` prints `null` when there is no
# such tunnel; anything that is not the list (a log line) is skipped.
cf() { cloudflared --config "$empty" tunnel "$@" </dev/null; }
tunnel_id() { cf list --name "$name" --output json | jq -r 'if type == "array" then (.[0].id // empty) else empty end'; }
id=$(tunnel_id)
if [ -z "$id" ]; then
  cf create "$name"
  id=$(tunnel_id)
fi
[ -n "$id" ] || { echo "the tunnel $name is not listed after creating it" >&2; exit 1; }
cred=$HOME/.cloudflared/$id.json
[ -f "$cred" ] || { echo "the tunnel $name exists, but its credentials are not in ~/.cloudflared on $(hostname): copy them there or delete the tunnel in Cloudflare" >&2; exit 1; }
for h in "$@"; do
  cf route dns --overwrite-dns "$id" "$h"
done
mkdir -p cloudflared
umask 077
cp "$cred" "cloudflared/$id.json"
printf 'tunnel: %s\ncredentials-file: /etc/cloudflared/%s.json\ningress:\n  - service: http://caddy:80\n' "$id" "$id" > "$cfg"
echo "tunnel $name is set up: infra/nas/$cfg, $# hosts"
REMOTE
}

# Renames hosts of a stack that already runs: NAME=host for any of APP_DOMAIN, API_DOMAIN,
# SITE_DOMAIN, IMG_DOMAIN and S3_DOMAIN. On JODA it points the new names at the stack's tunnel
# (CNAME; the records of the former names stay), writes them into the env file and keeps each
# former name as OLD_<NAME>, which Caddy answers with a redirect to the new one: a link in an
# e-mail that was already sent still opens. Nothing is restarted, the next deploy applies it.
# DNS is the owner's, so the owner runs it. It can be run again. --dry-run prints the plan.
hosts() {
  local p=$1; shift
  stack "$p"
  local dry=apply kv given=''
  local re='^(APP|API|SITE|IMG|S3)_DOMAIN=[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$'
  for kv in "$@"; do
    if [ "$kv" = --dry-run ]; then dry=--dry-run; continue; fi
    if ! [[ $kv =~ $re ]]; then
      echo "hosts takes APP_DOMAIN|API_DOMAIN|SITE_DOMAIN|IMG_DOMAIN|S3_DOMAIN=<host name> and --dry-run, got '$kv'" >&2; exit 2
    fi
    given="$given $kv"
  done
  [ -n "$given" ] || { echo "hosts: give at least one NAME=<host name>" >&2; exit 2; }
  # shellcheck disable=SC2086
  ssh "$JODA" "bash -s -- $(printf '%q ' "$p" "$ENVF" "$dry" $given)" <<'REMOTE'
set -euo pipefail
p=$1 envf=$2 dry=$3; shift 3
cd ~/deploy/terrareality/infra/nas
[ -f "$envf" ] || { echo "missing $envf on $(hostname): this stack was never set up" >&2; exit 1; }
umask 077
# A value of the env file as bash and docker compose read it (other names may be used in it).
# The changes are made in a copy that replaces the file in one step at the end.
file=$envf
value() { (set -a; . "./$file"; set +a; printf '%s' "${!1:-}"); }
all='APP_DOMAIN API_DOMAIN SITE_DOMAIN IMG_DOMAIN S3_DOMAIN'
changes= formers= after=
for name in $all; do
  cur=$(value "$name") new=$cur
  for kv in "$@"; do
    if [ "${kv%%=*}" = "$name" ]; then new=${kv#*=}; fi
  done
  after="$after $new"
  [ "$new" != "$cur" ] || continue
  echo "$name: ${cur:-not set} -> $new"
  changes="$changes $name=$new"
  formers="$formers ${cur:--}"
done
# shellcheck disable=SC2086
twice=$(printf '%s\n' $after | sort | uniq -d | tr '\n' ' ')
[ -z "$twice" ] || { echo "two hosts would share one name: $twice" >&2; exit 1; }
[ -n "$changes" ] || echo "$envf has these names already"
id=
case ":$(value COMPOSE_FILE):" in
  *:docker-compose.tunnel.yml:*)
    cfg=$(value CLOUDFLARED_CONFIG)
    cfg=cloudflared/${cfg:-config.yml}
    id=$(sed -n 's/^tunnel: *//p' "$cfg" 2>/dev/null | head -n 1) || true
    [ -n "$id" ] || { echo "no tunnel in infra/nas/$cfg: scripts/joda.sh tunnel $p sets it up first" >&2; exit 1; } ;;
esac
# A value written by hand may hold a former name (the example file derives them all from the five).
leftovers() {
  local old left
  for old in $formers; do
    [ "$old" != - ] || continue
    left=$(grep -F -- "$old" "$file" | cut -d= -f1 | grep -v -E '^(OLD_)?(APP|API|SITE|IMG|S3)_DOMAIN$' | tr '\n' ' ' || true)
    [ -z "$left" ] || echo "note: $old $1 in: $left(edit $envf)"
  done
}
if [ "$dry" = --dry-run ]; then
  if [ -n "$id" ]; then echo "would point at this stack's tunnel (CNAME, an existing record of that name is replaced):$(printf ' %s' "${@#*=}")"
  else echo "this stack has no tunnel: the DNS records of the new names are yours to set"; fi
  [ -z "$changes" ] || echo "would write the new names into $envf and keep the former ones as OLD_<NAME> (redirects after the next deploy)"
  leftovers "would stay written"
  exit 0
fi
if [ -n "$id" ]; then
  command -v cloudflared >/dev/null || { echo "cloudflared is not installed on $(hostname)" >&2; exit 1; }
  [ -f ~/.cloudflared/cert.pem ] || { echo "no ~/.cloudflared/cert.pem on $(hostname): cloudflared tunnel login first" >&2; exit 1; }
  # An existing ~/.cloudflared/config.yml with `tunnel:` would win over the arguments.
  empty=$(mktemp --suffix .yml)
  trap 'rm -f "$empty" "$envf.hosts" "$envf.hosts.tmp"' EXIT
  echo '{}' > "$empty"
  for kv in "$@"; do
    # This script arrives on stdin, so no command may read it.
    cloudflared --config "$empty" tunnel route dns --overwrite-dns "$id" "${kv#*=}" </dev/null
  done
else
  trap 'rm -f "$envf.hosts" "$envf.hosts.tmp"' EXIT
  echo "note: this stack has no tunnel: point the DNS records of the new names at this box yourself"
fi
file=$envf.hosts
cp -p "$envf" "$file"
# The first line NAME=... gets the value; a name the file does not have is added.
set_line() {
  awk -v n="$1=" -v kv="$1=$2" 'index($0, n) == 1 && !done { print kv; done = 1; next } { print } END { if (!done) print kv }' \
    "$file" > "$file.tmp"
  cat "$file.tmp" > "$file"
  rm -f "$file.tmp"
}
# shellcheck disable=SC2086
set -- $formers
for kv in $changes; do
  name=${kv%%=*}
  if [ "$1" != - ]; then set_line "OLD_$name" "$1"; fi
  set_line "$name" "${kv#*=}"
  shift
done
# A former name that is a current one again (renamed back, or taken by another host) is no
# former name: Caddy refuses two sites with one address.
for name in $all; do
  old=$(value "OLD_$name")
  [ -n "$old" ] || continue
  for host in $after; do
    if [ "$host" = "$old" ]; then set_line "OLD_$name" ""; fi
  done
done
# A later line of the same name would win over the one that was changed: the file is judged by
# what it says when read, and replaced only when that is the plan.
# shellcheck disable=SC2086
set -- $after
for name in $all; do
  [ "$(value "$name")" = "$1" ] || { echo "$name does not read as $1 after the change (is the name set twice in $envf?): nothing written" >&2; exit 1; }
  shift
done
chmod 600 "$file"
mv "$file" "$envf"
file=$envf
for name in $all; do
  old=$(value "OLD_$name")
  [ -z "$old" ] || echo "former name kept as a redirect: $old -> $(value "$name")"
done
leftovers "is still written"
echo "done on $(hostname). Nothing was restarted: make deploy PROFILE=$p && scripts/joda.sh check $p"
REMOTE
  if [ "$dry" = apply ]; then event "hosts $p"; fi
}

# A new password for the role `temporal` (the Temporal databases of a stack with
# docker-compose.prod.yml). It is made on JODA and never shown: not in the output, not in an
# argument of a process, not in the database log. Order: ALTER ROLE, a sign-in with the new value,
# the env file, Temporal restarted with it. When a step fails, the role, the file and Temporal go
# back to the former value and the command ends with 1. The db container and the one-shots still
# carry the former value in their environment until the next deploy recreates them.
rotate_temporal() {
  local p=$1
  stack "$p"
  ssh "$JODA" "bash -s -- $(printf '%q ' "$PROJECT" "$ENVF" "$SITE" "$p")" <<'REMOTE'
set -euo pipefail
project=$1 envf=$2 site=$3 p=$4
cd ~/deploy/terrareality/infra/nas
[ -f "$envf" ] || { echo "missing infra/nas/$envf on $(hostname)" >&2; exit 1; }
umask 077
set -a; . "./$envf"; set +a
export SITE_DIST=./$site
case ":${COMPOSE_FILE:-}:" in
  *:docker-compose.prod.yml:*) ;;
  *) echo "$project has no Temporal database (COMPOSE_FILE in $envf is without docker-compose.prod.yml)" >&2; exit 1 ;;
esac
old=${TEMPORAL_DB_PASSWORD:-}
[ -n "$old" ] || { echo "TEMPORAL_DB_PASSWORD is empty in $envf" >&2; exit 1; }
dc() { docker compose -p "$project" --env-file "$envf" "$@"; }
# This script arrives on stdin: every command gets its own (a pipe or /dev/null).
health() { docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$(dc ps -q "$1" </dev/null)" 2>/dev/null </dev/null || true; }
# The value travels as hex inside the SQL on psql's stdin. The statement is not logged, and a
# failure is raised again without the text of the inner statement.
set_password() {
  printf "BEGIN;\nSET LOCAL log_statement = 'none';\nSET LOCAL log_min_error_statement = 'panic';\nSET LOCAL log_min_duration_statement = -1;\nDO \$do\$ BEGIN\n  EXECUTE format('ALTER ROLE temporal PASSWORD %%L', convert_from(decode('%s', 'hex'), 'UTF8'));\nEXCEPTION WHEN OTHERS THEN\n  RAISE EXCEPTION 'ALTER ROLE temporal failed (SQLSTATE %%)', SQLSTATE;\nEND \$do\$;\nCOMMIT;\n" \
    "$(printf '%s' "$1" | od -An -v -tx1 | tr -d ' \n')" \
    | dc exec -T db psql -U terra -d postgres -q -v ON_ERROR_STOP=1 >/dev/null
}
# True when the role signs in with the value over the container's network address (pg_hba asks
# for the password there; the socket and 127.0.0.1 are trusted). The value goes in as a password
# file on stdin.
can_login() {
  printf '*:*:*:temporal:%s\n' "$(printf '%s' "$1" | sed -e 's/[\\:]/\\&/g')" \
    | dc exec -T db sh -c 'umask 077; f=$(mktemp); cat > "$f"; PGPASSFILE=$f PGCONNECT_TIMEOUT=15 psql -w -h "$(hostname -i | cut -d" " -f1)" -U temporal -d temporal -Atqc "select 1" >/dev/null 2>&1; rc=$?; rm -f "$f"; exit $rc'
}
wait_temporal() { # up to ten minutes for a healthy Temporal (a loaded box starts it slowly)
  local i
  for i in $(seq 1 60); do
    [ "$(health temporal)" != healthy ] || return 0
    sleep 10
  done
  return 1
}
[ "$(health db)" = healthy ] || { echo "the db container of $project is not healthy: nothing changed" >&2; exit 1; }
can_login "$old" || { echo "the role temporal does not sign in with the value in $envf: nothing changed (is the role there, does Temporal run?)" >&2; exit 1; }
new=$(openssl rand -hex 32)
[ ${#new} = 64 ] || { echo "openssl rand gave no value: nothing changed" >&2; exit 1; }
if can_login "$new"; then echo "the sign-in check accepts any password (pg_hba trusts the container network?): nothing changed" >&2; exit 1; fi

changed=
restore() {
  echo "going back to the former password" >&2
  set_password "$old" || echo "FAIL  the role temporal could not be set back: ALTER ROLE temporal PASSWORD by hand, the value is TEMPORAL_DB_PASSWORD in $envf" >&2
  if [ -f "$envf.before-rotate" ]; then mv "$envf.before-rotate" "$envf"; fi
  # The shell's value wins over --env-file in docker compose: read the file again.
  set -a; . "./$envf"; set +a
  dc up -d --no-deps temporal </dev/null >/dev/null 2>&1 || true
  if wait_temporal; then echo "Temporal runs with the former password again" >&2
  else echo "FAIL  Temporal is not healthy after going back: scripts/joda.sh compose $p logs --tail 50 temporal" >&2; fi
}
on_exit() {
  rc=$?
  if [ -n "$changed" ]; then restore; [ "$rc" != 0 ] || rc=1; fi
  exit "$rc"
}
trap on_exit EXIT

cp -p "$envf" "$envf.before-rotate"
if ! set_password "$new"; then rm -f "$envf.before-rotate"; echo "ALTER ROLE failed: nothing changed" >&2; exit 1; fi
changed=1
can_login "$new" || { echo "the role temporal does not sign in with the new password" >&2; exit 1; }
PW=$new awk 'index($0, "TEMPORAL_DB_PASSWORD=") == 1 && !done { print "TEMPORAL_DB_PASSWORD=" ENVIRON["PW"]; done = 1; next } { print }' \
  "$envf" > "$envf.new"
grep -q '^TEMPORAL_DB_PASSWORD=.' "$envf.new" || { rm -f "$envf.new"; echo "$envf has no line TEMPORAL_DB_PASSWORD=" >&2; exit 1; }
mv "$envf.new" "$envf"
chmod 600 "$envf"
# The shell's value wins over --env-file in docker compose: read the file again.
set -a; . "./$envf"; set +a
dc up -d --no-deps temporal </dev/null
wait_temporal || { echo "Temporal is not healthy ten minutes after the restart with the new password" >&2; exit 1; }
changed=
rm -f "$envf.before-rotate"
echo "the role temporal of $project has a new password: role, $envf and Temporal use it (the value was not shown)"
echo "the db container and the one-shots carry the former value until the next deploy: make deploy PROFILE=$p"
REMOTE
  event "rotate temporal password $p"
}

# A read-only look at a deployed stack, for the minutes after a deploy and for a daily glance.
# On JODA: every service runs (one-shots exited with 0), the schema is the checkout's last
# migration, api and worker connect as terra_api, terractl works in the api container, a dump of
# every database is younger than 26 hours, nothing is near its memory limit, the logs of the last
# 15 minutes have no error, the mail relay speaks TLS (or mail is off); prod also the Temporal
# databases and the network range. From here: /healthz (waited for up to two minutes, so the check
# can follow a deploy at once) and the five hosts through the tunnel.
check() {
  local p=$1 rc=0 body='' app api www img s3 code h i old got formers
  stack "$p"
  if ! ssh "$JODA" "test -f $DIR/infra/nas/$ENVF"; then
    echo "FAIL  missing ~/$DIR/infra/nas/$ENVF on $JODA: this stack was never set up" >&2
    return 1
  fi
  read -r app api www img s3 formers < <(ssh "$JODA" "set -a; . $DIR/infra/nas/$ENVF; set +a; echo \"\$APP_DOMAIN \$API_DOMAIN \$SITE_DOMAIN \$IMG_DOMAIN \$S3_DOMAIN \${OLD_APP_DOMAIN:--}=\$APP_DOMAIN \${OLD_API_DOMAIN:--}=\$API_DOMAIN \${OLD_SITE_DOMAIN:--}=\$SITE_DOMAIN \${OLD_IMG_DOMAIN:--}=\$IMG_DOMAIN \${OLD_S3_DOMAIN:--}=\$S3_DOMAIN\"")
  # Right after a deploy the api needs a moment: /healthz gets two minutes before the rest is judged.
  for i in 1 2 3 4 5 6 7 8 9 10 11 12; do
    body=$(curl -sS -m 10 "https://$api/healthz" 2>&1) || true
    case $body in *'},"status":"ok"}') break ;; esac
    if [ "$i" != 12 ]; then sleep 10; fi
  done
  ssh "$JODA" "bash -s -- $(printf '%q ' "$PROJECT" "$ENVF" "$SITE")" <<'REMOTE' || rc=1
set -uo pipefail
project=$1 envf=$2 site=$3
cd ~/deploy/terrareality/infra/nas || exit 1
[ -f "$envf" ] || { echo "FAIL  missing infra/nas/$envf on $(hostname)"; exit 1; }
set -a; . "./$envf"; set +a
export SITE_DIST=./$site
# This script arrives on stdin: a command that reads it (exec does) would eat the rest.
dc() { docker compose -p "$project" --env-file "$envf" "$@" </dev/null; }
sql() { dc exec -T db psql -U terra -d terra -At -c "$1" 2>/dev/null; }
fail=0
ok() { echo "ok    $*"; }
bad() { echo "FAIL  $*"; fail=1; }
note() { echo "note  $*"; }
case ":${COMPOSE_FILE:-}:" in *:docker-compose.prod.yml:*) prod=1 ;; *) prod= ;; esac

services=$(dc config --services 2>/dev/null | sort)
[ -n "$services" ] || bad "docker compose config fails for $project"
ps=$(dc ps -a --format '{{.Service}} {{.State}} {{.ExitCode}} {{.Health}}' 2>/dev/null)
for s in $services; do
  # shellcheck disable=SC2046
  set -- $(printf '%s\n' "$ps" | awk -v s="$s" '$1 == s {print; exit}')
  state=${2:-missing} code=${3:-} health=${4:-}
  case $s in
    migrate|temporal-schema|temporal-namespace)
      if [ "$state" = exited ] && [ "$code" = 0 ]; then ok "$s finished"
      elif [ "$state" = running ]; then note "$s still runs (a one-shot of the deploy)"
      else bad "$s: $state, exit code ${code:-none}"; fi ;;
    *)
      if [ "$state" != running ]; then bad "$s: $state"
      elif [ "$health" = unhealthy ]; then bad "$s: unhealthy"
      elif [ "$health" = starting ]; then note "$s runs, its health check has not passed yet"
      else ok "$s runs${health:+ ($health)}"; fi ;;
  esac
done

have=$(sql "select max(version_id) from goose_db_version")
last=$(ls ../../services/api/migrations 2>/dev/null | sed -n 's/^0*\([0-9][0-9]*\)_.*\.sql$/\1/p' | sort -n | tail -1)
if [ -z "$have" ]; then bad "cannot read goose_db_version"
elif [ "$have" = "$last" ]; then ok "schema $have, the last migration of the mirrored checkout"
else bad "schema $have, the mirrored checkout ends with migration ${last:-?}"; fi
roles=$(sql "select usename || '=' || count(*) from pg_stat_activity where datname = 'terra' and usename is not null group by usename order by usename" | tr '\n' ' ')
case " $roles" in
  *" terra_api="*) ok "database connections: $roles" ;;
  *) bad "nothing is connected as terra_api (connections: ${roles:-none})" ;;
esac
if [ -n "$prod" ]; then
  n=$(sql "select count(*) from pg_database where datname in ('temporal', 'temporal_visibility')")
  if [ "$n" = 2 ]; then ok "Temporal databases exist"; else bad "Temporal databases: ${n:-0} of 2"; fi
  net=$(docker network inspect "${project}_default" -f '{{range .IPAM.Config}}{{.Subnet}}{{end}}' </dev/null 2>/dev/null)
  if [ -n "$net" ] && [ "$net" = "${TERRA_SUBNET:-}" ]; then ok "network range $net"; else bad "network range '$net' is not TERRA_SUBNET"; fi
fi
if dc exec -T api /app/terractl rotate-secrets --dry-run >/dev/null 2>&1; then ok "terractl runs in the api container"
else bad "terractl rotate-secrets --dry-run fails in the api container"; fi

dir=${TERRA_POOL_DIR:-./data}/backups
for d in terra ${prod:+temporal temporal_visibility}; do
  f=$(find "$dir" -maxdepth 1 -name "$d-*.dump" -mmin -1560 2>/dev/null | sort | tail -1)
  if [ -n "$f" ]; then ok "backup $(basename "$f") $(du -h "$f" | cut -f1)"; else bad "no dump of $d younger than 26 hours"; fi
done

# shellcheck disable=SC2046
high=$(docker stats --no-stream --format '{{.Name}} {{.MemPerc}}' $(dc ps -q) </dev/null 2>/dev/null \
  | awk '{p = $2; sub("%", "", p); if (p + 0 >= 90) printf "%s %s  ", $1, $2}')
if [ -z "$high" ]; then ok "every container is under 90 % of its memory limit"; else bad "near the memory limit: $high"; fi

errors=$(dc logs --no-log-prefix --since 15m api worker 2>/dev/null | grep -c '"level":"ERROR"')
if [ "$errors" = 0 ]; then ok "no error in the api and worker logs of the last 15 minutes"
else bad "$errors error lines in the api and worker logs of the last 15 minutes (scripts/joda.sh compose <profile> logs --since 15m api worker)"; fi
dc logs --no-log-prefix api worker 2>/dev/null | grep -o '"msg":"config: [^"]*"' | sort -u \
  | sed 's/^"msg":"config: \(.*\)"$/note  configuration warning: \1/'

if [ -z "${SMTP_ADDR:-}" ]; then
  note "mail is off (SMTP_ADDR is empty): nobody can be invited or sign in by link"
else
  port=${SMTP_ADDR##*:}
  starttls="-starttls smtp"
  if [ "$port" = 465 ]; then starttls=; fi
  # shellcheck disable=SC2086
  if echo QUIT | timeout 20 openssl s_client $starttls -connect "$SMTP_ADDR" -servername "${SMTP_ADDR%:*}" 2>/dev/null \
    | grep -q 'Verify return code: 0 (ok)'; then ok "the mail relay (port $port) speaks TLS with a valid certificate"
  else bad "the mail relay (port $port) does not answer with TLS and a valid certificate"; fi
fi
exit $fail
REMOTE
  case $body in
    *'},"status":"ok"}') echo "ok    https://$api/healthz" ;;
    *) echo "FAIL  https://$api/healthz: ${body:-no answer}"; rc=1 ;;
  esac
  echo "note  version $(curl -sS -m 20 "https://$api/v1/version" 2>&1 | tr -d '\n')"
  if [ "$p" = prod ]; then
    if curl -sS -o /dev/null -D - -m 20 "https://$api/healthz" 2>/dev/null | grep -qi '^strict-transport-security:'; then
      echo "ok    the api sends Strict-Transport-Security"
    else
      echo "FAIL  the api does not send Strict-Transport-Security"; rc=1
    fi
  fi
  for h in "$app" "$www"; do
    code=$(curl -s -o /dev/null -m 20 -w '%{http_code}' "https://$h/" || true)
    if [ "$code" = 200 ]; then echo "ok    https://$h/ $code"; else echo "FAIL  https://$h/ answers $code"; rc=1; fi
  done
  # The media hosts answer an anonymous request with an error of their own; 5xx (Cloudflare's 530:
  # the tunnel is down) or no answer means the host does not reach the stack.
  for h in "$img" "$s3"; do
    code=$(curl -s -o /dev/null -m 20 -w '%{http_code}' "https://$h/" || true)
    case $code in
      000|5*) echo "FAIL  https://$h/ answers $code"; rc=1 ;;
      *) echo "ok    https://$h/ reaches the stack ($code)" ;;
    esac
  done
  # A renamed host: the former name must lead to the same path on the new one (links in sent mail).
  for h in $formers; do
    old=${h%%=*}
    [ "$old" != - ] || continue
    got=$(curl -s -o /dev/null -m 20 -w '%{http_code} %{redirect_url}' "https://$old/former?name=1" || true)
    if [ "$got" = "307 https://${h#*=}/former?name=1" ]; then echo "ok    https://$old redirects to ${h#*=}"
    else echo "FAIL  https://$old/former?name=1 answers '$got', not a redirect to https://${h#*=}/former?name=1"; rc=1; fi
  done
  if [ $rc = 0 ]; then echo "$PROJECT: nothing wrong found"; else echo "$PROJECT: see FAIL above" >&2; fi
  return $rc
}

images() {
  sync
  local version commit built
  version=$(git -C "$ROOT" describe --tags --always --dirty)
  commit=$(git -C "$ROOT" rev-parse HEAD)
  built=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  remote docker build -f services/api/Dockerfile -t terra/api \
    --build-arg "VERSION=$version" --build-arg "COMMIT=$commit" --build-arg "BUILT_AT=$built" services/api
  remote docker build -f apps/web/Dockerfile -t terra/web .
  remote docker build -t terra/vision services/vision
  event "images $version"
}

restore_test() {
  sync
  remote scripts/restore-test.sh
}

cmd=${1:-}; shift || true
case $cmd in
  dev) dev "$@" ;;
  deploy) deploy "${1:?profile qa|prod}" ;;
  compose) compose "${1:?profile qa|prod}" "${@:2}" ;;
  init-env) init_env "${1:?profile qa|prod}" "${@:2}" ;;
  tunnel) tunnel "${1:?profile qa|prod}" "${2:-}" ;;
  hosts) hosts "${1:?profile qa|prod}" "${@:2}" ;;
  rotate-temporal-password) rotate_temporal "${1:?profile prod}" ;;
  check) check "${1:?profile qa|prod}" ;;
  images) images ;;
  restore-test) restore_test ;;
  sync) sync ;;
  sync-check) sync_check ;;
  *) sed -n '2,27p' "$0" >&2; exit 2 ;;
esac
