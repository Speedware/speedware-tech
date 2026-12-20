#!/usr/bin/env bash
set -euo pipefail

release=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=/opt/speedware
backups=/var/backups/speedware
settings=/etc/speedware.env

as_postgres() { (cd / && runuser -u postgres -- "$@"); }

activate() {
  ln -sfn "$1" "$root/current"
  systemctl restart speedware
  for _ in $(seq 30); do
    if curl -fsS -o /dev/null http://127.0.0.1:3000/healthz 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}

if ! command -v psql >/dev/null || ! command -v nginx >/dev/null || ! command -v curl >/dev/null; then
  echo "Устанавливаю PostgreSQL и nginx"
  apt-get update -qq
  DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends postgresql nginx curl openssl >/dev/null
fi

id speedware >/dev/null 2>&1 || useradd --system --home-dir /var/lib/speedware --shell /usr/sbin/nologin speedware
[ "$(as_postgres psql -tAc "SELECT 1 FROM pg_roles WHERE rolname = 'speedware'")" = 1 ] || as_postgres createuser speedware
[ "$(as_postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname = 'speedware'")" = 1 ] ||
  as_postgres createdb -O speedware -E UTF8 -T template0 --locale C.UTF-8 speedware

if [ ! -f "$settings" ]; then
  (umask 077; cat > "$settings" <<ENV
SITE_URL=https://speedware.tech
TRUST_PROXY=2
MAX_UPLOAD_MB=2048
ADMIN_LOGIN=admin
ADMIN_PASSWORD=$(openssl rand -hex 12)
ENV
  )
  echo "Настройки и пароль админ-панели: $settings"
fi

previous=$(readlink "$root/current" || true)
if [ -n "$previous" ]; then
  mkdir -p -m 700 "$backups"
  dump=$backups/db-$(date -u +%Y%m%d-%H%M%S).sql.gz
  (umask 077; as_postgres pg_dump speedware | gzip > "$dump.part")
  mv "$dump.part" "$dump"
  find "$backups" -name 'db-*.sql.gz' | sort -r | tail -n +6 | xargs -r rm -f
fi

install -m 644 "$release/speedware.service" /etc/systemd/system/speedware.service
systemctl daemon-reload
systemctl enable -q speedware

if ! activate "$release"; then
  journalctl -u speedware -n 30 --no-pager
  if [ -n "$previous" ]; then
    activate "$previous" || true
    echo "Новая версия не запустилась, возвращена предыдущая" >&2
  fi
  exit 1
fi

install -m 644 "$release/nginx.conf" /etc/nginx/sites-available/speedware-app
ln -sfn ../sites-available/speedware-app /etc/nginx/sites-enabled/speedware
nginx -t -q
systemctl reload nginx

find "$root/releases" -mindepth 1 -maxdepth 1 -type d | sort -r | tail -n +4 | xargs -r rm -rf
echo "Готово"
