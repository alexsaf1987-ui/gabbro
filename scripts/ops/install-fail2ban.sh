#!/usr/bin/env bash
# install-fail2ban.sh — идемпотентная установка fail2ban с sshd-джейлом (D-051, Этап 28).
#
# Ставится «на постоянку» на демо VPS и прод proxsmax. Параметры джейла: bantime=1h,
# findtime=10m, maxretry=5 (D-051 решение 1). nginx-джейлы отложены: логи nginx живут
# внутри контейнера, а HTTP rate-limit уже есть (D-022, TASK-121).
#
# Запуск на сервере (root):
#   bash scripts/ops/install-fail2ban.sh          # установить/обновить и проверить
#   bash scripts/ops/install-fail2ban.sh --check  # только проверить (код возврата 0/1)
#
# С dev-машины (WSL) через stdin:
#   ssh proxsmax 'bash -s' < scripts/ops/install-fail2ban.sh
#   ssh proxsmax 'bash -s -- --check' < scripts/ops/install-fail2ban.sh
#
# Скрипт идемпотентен: повторный запуск не дублирует конфиги и не перезапускает службу,
# если ничего не изменилось. Ручные правки файла-джейла перезаписываются (он наш).
set -euo pipefail

JAIL_FILE=/etc/fail2ban/jail.d/gabbro-sshd.local
CHECK_ONLY=0
[ "${1:-}" = "--check" ] && CHECK_ONLY=1

if [ "$(id -u)" != "0" ]; then
  echo "install-fail2ban: FAIL — требуется root" >&2
  exit 1
fi

status() {
  echo "fail2ban: active=$(systemctl is-active fail2ban 2>/dev/null || echo unknown)" \
    "enabled=$(systemctl is-enabled fail2ban 2>/dev/null || echo unknown)"
  fail2ban-client status sshd 2>/dev/null || echo "fail2ban: jail sshd недоступен"
}

if [ "$CHECK_ONLY" = "1" ]; then
  if systemctl is-active --quiet fail2ban && fail2ban-client status sshd >/dev/null 2>&1; then
    status
    echo "install-fail2ban: OK (--check)"
    exit 0
  fi
  status
  echo "install-fail2ban: FAIL — fail2ban не активен или sshd-джейл отсутствует" >&2
  exit 1
fi

echo "[1/3] пакет fail2ban"
if command -v fail2ban-client >/dev/null 2>&1; then
  echo "  уже установлен: $(fail2ban-client --version 2>/dev/null | head -1 || echo fail2ban)"
else
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y -qq --no-install-recommends fail2ban
  echo "  установлен"
fi

echo "[2/3] sshd-джейл ($JAIL_FILE)"
mkdir -p /etc/fail2ban/jail.d
read -r -d '' JAIL_CONTENT <<'EOF' || true
# Управляется scripts/ops/install-fail2ban.sh (D-051). Ручные правки будут перезаписаны.
[sshd]
enabled = true
port = ssh
filter = sshd
backend = systemd
bantime = 1h
findtime = 10m
maxretry = 5
EOF

changed=0
if [ ! -f "$JAIL_FILE" ] || [ "$(cat "$JAIL_FILE")" != "$JAIL_CONTENT" ]; then
  printf '%s\n' "$JAIL_CONTENT" > "$JAIL_FILE"
  changed=1
  echo "  конфиг обновлён"
else
  echo "  конфиг уже актуален"
fi

echo "[3/3] служба"
systemctl enable fail2ban >/dev/null 2>&1 || true
if [ "$changed" = "1" ]; then
  systemctl restart fail2ban
else
  systemctl start fail2ban 2>/dev/null || true
fi
sleep 1
status

if systemctl is-active --quiet fail2ban && fail2ban-client status sshd >/dev/null 2>&1; then
  echo "install-fail2ban: OK"
else
  echo "install-fail2ban: FAIL — служба не поднялась или джейл sshd не активен" >&2
  exit 1
fi
