#!/usr/bin/env bash
set -euo pipefail

REPO=https://github.com/Speedware/speedware-tech.git
INSTALL_DIR=${SPEEDWARE_DIR:-/opt/speedware-tech}
KEEP_BACKUPS=5

say() { printf '\033[1m%s\033[0m\n' "$*"; }
die() { printf 'Ошибка: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'TEXT'
./deploy.sh                  установить или обновить сайт
./deploy.sh --no-pull        то же, но без загрузки кода из Git
./deploy.sh backup           сохранить базу и файлы в backups/
./deploy.sh restore <архив>  восстановить из архива
TEXT
}

install_tools() {
  if ! command -v docker >/dev/null; then
    say "Устанавливаю Docker"
    curl -fsSL https://get.docker.com | sh
  fi
  docker compose version >/dev/null 2>&1 || die "нужен плагин Docker Compose"
  docker info >/dev/null 2>&1 || die "Docker не отвечает: запустите его или выполните скрипт от root"
}

bootstrap() {
  [ "$(id -u)" = 0 ] || die "первую установку запустите от root или через sudo"
  if ! command -v git >/dev/null; then
    say "Устанавливаю Git"
    if command -v apt-get >/dev/null; then apt-get update -qq && apt-get install -y -qq git
    elif command -v dnf >/dev/null; then dnf install -y -q git
    else die "установите git и повторите"
    fi
  fi
  [ -d "$INSTALL_DIR/.git" ] || git clone "$REPO" "$INSTALL_DIR"
  exec "$INSTALL_DIR/deploy.sh" "$@"
}

setting() { sed -n "s/^$1=//p" .env | tail -n 1; }

port_free() { ! (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

create_env() {
  local profile=
  if [ "$(uname)" = Linux ] && port_free 80 && port_free 443; then profile=caddy; fi
  (umask 077; sed \
    -e "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$(openssl rand -hex 24)/" \
    -e "s/^ADMIN_PASSWORD=.*/ADMIN_PASSWORD=$(openssl rand -hex 12)/" \
    -e "s/^COMPOSE_PROFILES=.*/COMPOSE_PROFILES=$profile/" \
    .env.example > .env)
  say "Создан .env: логин и пароль админ-панели — в ADMIN_LOGIN и ADMIN_PASSWORD"
}

dump_db() { docker compose exec -T db pg_dump -U speedware speedware | gzip; }

backup_db() {
  mkdir -p backups
  local file
  file=backups/db-$(date +%Y%m%d-%H%M%S).sql.gz
  (umask 077; dump_db > "$file.part") || { rm -f "$file.part"; die "не удалось сохранить базу, обновление остановлено"; }
  mv "$file.part" "$file"
  say "База сохранена: $file"
  find backups -name 'db-*.sql.gz' | sort -r | tail -n +$((KEEP_BACKUPS + 1)) | while read -r old; do rm -f "$old"; done
}

backup_full() {
  mkdir -p backups
  local file tmp
  file=backups/full-$(date +%Y%m%d-%H%M%S).tar
  tmp=$(mktemp -d backups/tmp.XXXXXX)
  trap 'rm -rf "$tmp"' EXIT
  dump_db > "$tmp/db.sql.gz"
  docker compose exec -T app tar -C /data -cf - . > "$tmp/data.tar"
  (umask 077; tar -C "$tmp" -cf "$tmp/full.tar" db.sql.gz data.tar)
  mv "$tmp/full.tar" "$file"
  rm -rf "$tmp"
  trap - EXIT
  say "Готово: $file"
}

restore() {
  local source=${1:-} tmp answer dump data=
  [ -f "$source" ] || die "укажите архив из backups/"
  if [ "${2:-}" != --yes ]; then
    read -r -p "Заменить текущие данные содержимым $source? [y/N] " answer </dev/tty
    [ "$answer" = y ] || die "отменено"
  fi
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  case $source in
    *.sql.gz) dump=$source ;;
    *) tar -C "$tmp" -xf "$source" db.sql.gz data.tar || die "архив повреждён"
       dump=$tmp/db.sql.gz; data=$tmp/data.tar
       tar -tf "$data" >/dev/null || die "архив повреждён" ;;
  esac
  gzip -t "$dump" || die "архив повреждён"
  docker compose up -d --wait db
  docker compose stop app
  { echo 'DROP SCHEMA public CASCADE; CREATE SCHEMA public;'; gunzip -c "$dump"; } |
    docker compose exec -T db psql -q -1 -v ON_ERROR_STOP=1 -U speedware speedware >/dev/null ||
    { docker compose start app; die "база не восстановлена, прежние данные на месте"; }
  if [ -n "$data" ]; then
    docker compose run --rm -T --no-deps app sh -c 'find /data -mindepth 1 -delete && tar -C /data -xf -' < "$data"
  fi
  docker compose up -d --wait
  rm -rf "$tmp"
  trap - EXIT
  say "Восстановлено из $source"
}

pull_code() {
  [ -d .git ] || return 0
  local before
  before=$(git rev-parse HEAD)
  git pull --ff-only || die "не удалось обновить код: проверьте сеть и git status"
  if [ "$before" != "$(git rev-parse HEAD)" ]; then exec ./deploy.sh --no-pull; fi
}

app_image() { docker compose config --images app | grep -v '^postgres:' | head -n 1; }

image_id() { docker image inspect -f '{{.Id}}' "$1" 2>/dev/null || true; }

start() { docker compose up -d --no-build --wait --wait-timeout 180 "$@"; }

deploy() {
  [ -f .env ] || create_env
  docker compose config -q
  local image previous stale
  image=$(app_image)
  previous=${image%:*}:previous
  stale=$(image_id "$previous")
  if [ -n "$(image_id "$image")" ]; then docker tag "$image" "$previous"; fi

  say "Собираю образ"
  docker compose build app
  if [ -n "$(docker compose ps -q --status running db)" ]; then backup_db; fi

  say "Запускаю"
  if ! start; then
    docker compose logs --tail 40 app || true
    [ -n "$(image_id "$previous")" ] || die "сайт не запустился, журнал выше"
    say "Возвращаю предыдущую версию"
    docker tag "$previous" "$image"
    start || die "предыдущая версия тоже не запустилась, база сохранена в backups/"
    die "новая версия не запустилась, работает предыдущая"
  fi
  if [ -n "$stale" ] && [ "$stale" != "$(image_id "$previous")" ] && [ "$stale" != "$(image_id "$image")" ]; then
    docker rmi "$stale" >/dev/null 2>&1 || true
  fi

  local port
  port=$(setting APP_PORT)
  if [ "$(setting COMPOSE_PROFILES)" = caddy ]; then
    say "Готово: https://$(setting SITE_DOMAIN)"
  else
    say "Готово: http://127.0.0.1:${port:-3000}"
    echo "Во внешнем Caddy укажите: reverse_proxy 127.0.0.1:${port:-3000}"
  fi
}

main() {
  local root
  root=$(cd "$(dirname "${BASH_SOURCE[0]:-.}")" && pwd)
  if [ -z "${BASH_SOURCE[0]:-}" ] || [ ! -f "$root/docker-compose.yml" ]; then bootstrap "$@"; fi
  cd "$root"
  case ${1:-} in
    -h|--help|help) usage ;;
    backup) install_tools; backup_full ;;
    restore) install_tools; restore "${@:2}" ;;
    --no-pull) install_tools; deploy ;;
    '') install_tools; pull_code; deploy ;;
    *) usage; exit 1 ;;
  esac
}

main "$@"
exit
