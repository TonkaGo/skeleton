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

# Bundles with tables of their own get a schema and a login that reaches
# nothing else. The address in .env leads the server there.
bundles=$(docker compose run --rm --no-deps -T tonkago migrate bundles </dev/null)
for key in $bundles; do
    [[ $key =~ ^[a-z][a-z0-9_-]{0,40}$ ]] || { echo "Unexpected bundle key." >&2; exit 1; }
    name=${key//-/_}
    schema=tg_$name
    role=${schema}_runtime
    variable=TONKAGO_BUNDLE_${name^^}_DATABASE_URL
    server='postgres:5432/tonkago?sslmode=disable'
    url=$(sed -n "s/^$variable=//p" .env)
    if [[ -z $url ]]; then
        [[ $(sql <<<"SELECT to_regclass('public.goose_bundle_$name') IS NULL") == t ]] || {
            echo "The tables of the bundle $key are in the schema public. Move them to $schema or set $variable in .env." >&2
            exit 1
        }
        # A role without its password in .env gets a new password.
        url="postgres://$role:$(openssl rand -hex 32)@$server"
        printf '\n%s=%s\n' "$variable" "$url" >>.env
    fi
    password=${url#"postgres://$role:"}
    password=${password%"@$server"}
    [[ $password =~ ^[0-9a-f]{64}$ ]] || { echo "The bundle $key uses its own database account from .env."; continue; }
    sql <<SQL
SELECT 'CREATE ROLE $role' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='$role') \gexec
ALTER ROLE $role LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '$password';
CREATE SCHEMA IF NOT EXISTS $schema;
ALTER ROLE $role SET search_path = $schema;
SQL
    TONKAGO_DATABASE_URL="postgres://tonkago:$owner@$server&search_path=$schema,public" \
        docker compose run --rm --no-deps -T -e TONKAGO_DATABASE_URL tonkago migrate up --bundle "$key" </dev/null
    sql <<SQL
GRANT USAGE ON SCHEMA $schema TO $role;
SELECT format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I.%I TO $role', schemaname, tablename)
FROM pg_tables WHERE schemaname='$schema' AND left(tablename,6)<>'goose_' \gexec
SELECT format('GRANT USAGE ON SEQUENCE %I.%I TO $role', schemaname, sequencename)
FROM pg_sequences WHERE schemaname='$schema' AND left(sequencename,6)<>'goose_' \gexec
SQL
done
