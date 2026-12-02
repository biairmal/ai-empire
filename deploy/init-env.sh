#!/usr/bin/env bash
# Writes deploy/.env with fresh secrets, once. An existing file is left alone:
# the Postgres passwords and identity's email keys must not change after the
# first start. Edit OWNER_EMAIL, DOMAIN and BIND_ADDR in it before `make up`
# on a VPS (BIND_ADDR is the machine's Tailscale address there).
set -euo pipefail

env_file="$(dirname "$0")/.env"
secret() { openssl rand -base64 32; }

if [[ -f "$env_file" ]]; then
    # A file written before the credential keys existed gets them once.
    if ! grep -q '^CREDENTIAL_ENCRYPTION_KEY=' "$env_file"; then
        printf 'CREDENTIAL_ENCRYPTION_KEY=%s\nCREDENTIAL_BLIND_INDEX_KEY=%s\n' "$(secret)" "$(secret)" >> "$env_file"
        echo "init-env: added credential keys to $env_file"
    fi
    exit 0
fi

umask 077
cat > "$env_file" <<ENV
# Written by deploy/init-env.sh. Secrets: never commit this file.
APP_ENV=local
DOMAIN=localhost
BIND_ADDR=127.0.0.1

# The owner, created on identity's first start. The first sign-in asks for a
# new password.
OWNER_EMAIL=owner@example.com
OWNER_PASSWORD=$(openssl rand -hex 12)

POSTGRES_PASSWORD=$(secret)
DB_PASSWORD=$(openssl rand -hex 24)
IDENTITY_DB_PASSWORD=$(openssl rand -hex 24)
EMAIL_ENCRYPTION_KEY=$(secret)
EMAIL_BLIND_INDEX_KEY=$(secret)
SESSION_SECRET=$(secret)
# Encrypt stored credentials. Losing them loses every stored token.
CREDENTIAL_ENCRYPTION_KEY=$(secret)
CREDENTIAL_BLIND_INDEX_KEY=$(secret)

BACKUP_KEEP_DAYS=14
ENV
echo "init-env: wrote $env_file (owner $(grep ^OWNER_EMAIL= "$env_file" | cut -d= -f2), password in OWNER_PASSWORD)"
