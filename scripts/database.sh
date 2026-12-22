#!/usr/bin/env bash
# Skeleton only. Run before starting the web server.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
sql() {
    docker compose exec -T postgres psql -XqAt -U tonkago -d tonkago -v ON_ERROR_STOP=1
}
password=$(sed -n 's/^TG_RUNTIME_PASSWORD=//p' .env)
if [[ -z $password ]]; then
    [[ $(sql <<<"SELECT count(*) FROM pg_roles WHERE rolname='tg_runtime'") == 0 ]] || {
        echo "Restore the original runtime secret before continuing." >&2
        exit 1
    }
    password=$(openssl rand -hex 32)
    chmod 600 .env
    printf '\nTG_RUNTIME_PASSWORD=%s\n' "$password" >>.env
fi
[[ $password =~ ^[0-9a-f]{64}$ ]] || exit 1
# The maintenance URL exists only in the one-shot CLI container.
owner=$(docker compose exec -T postgres printenv POSTGRES_PASSWORD)
TONKAGO_DATABASE_URL="postgres://tonkago:$owner@postgres:5432/tonkago?sslmode=disable" \
    docker compose run --rm --no-deps -T -e TONKAGO_DATABASE_URL tonkago migrate up --core
sql <<SQL
BEGIN;
SELECT 'CREATE ROLE tg_runtime LOGIN PASSWORD ''$password''' WHERE NOT EXISTS
    (SELECT FROM pg_roles WHERE rolname='tg_runtime') \gexec
SELECT 1 / count(*) FROM pg_roles WHERE rolname='tg_runtime'
AND rolcanlogin AND NOT (rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls)
AND NOT has_schema_privilege('tg_runtime','public','CREATE');
GRANT USAGE ON SCHEMA public TO tg_runtime;
SELECT format('GRANT SELECT, INSERT, UPDATE, DELETE ON public.%I TO tg_runtime', tablename)
FROM pg_tables WHERE schemaname='public' AND tablename !~ '^(goose|newsletter|ai|seo)_' \gexec
SELECT format('GRANT USAGE ON SEQUENCE public.%I TO tg_runtime', sequencename)
FROM pg_sequences WHERE schemaname='public' AND sequencename !~ '^(goose|newsletter|ai|seo)_' \gexec
COMMIT;
SQL
