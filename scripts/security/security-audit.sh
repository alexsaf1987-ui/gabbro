#!/usr/bin/env bash
# security-audit.sh — SCA зависимостей и скан секретов (TASK-290, D-056).
#
# Проверки (воспроизводимо, вне `make verify`):
#   1) govulncheck ./...             — Go-зависимости (backend);
#   2) npm audit --audit-level=high  — уязвимости зависимостей frontend (весь граф);
#   3) gitleaks dir .                — секреты в рабочем дереве;
#   4) gitleaks git --log-opts=--all — секреты во всей истории git.
#
# Не входит в `make verify` (нужны сеть и инструменты): `make security-audit`. Read-only.
# Non-zero при: уязвимости, влияющей на код Go; high/critical в npm (весь граф);
# найденном секрете. Точные исключения — scripts/security/gitleaks.toml (документируются
# в docs/SECURITY.md). Инструменты ставит scripts/security/install-tools.sh.
#
# Отчёты: tmp/security/ (gitignored).
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

# Инструменты могут лежать вне дефолтного PATH (go install / ~/.local/bin).
for d in /usr/local/go/bin "$HOME/go/bin" "$HOME/.local/bin"; do
  case ":$PATH:" in
    *":$d:"*) ;;
    *) [ -d "$d" ] && PATH="$PATH:$d" ;;
  esac
done
export PATH

CONFIG="scripts/security/gitleaks.toml"
REPORT_DIR="${SECURITY_AUDIT_REPORT_DIR:-tmp/security}"
mkdir -p "$REPORT_DIR"

fail=0
ok() { printf 'security-audit: OK — %s\n' "$*"; }
err() { printf 'security-audit: FAIL — %s\n' "$*" >&2; fail=1; }
info() { printf 'security-audit: %s\n' "$*"; }

# --- 0. Инструменты и версии ---
have_govulncheck=1
have_gitleaks=1
command -v govulncheck >/dev/null 2>&1 || { err "govulncheck не найден (bash scripts/security/install-tools.sh)"; have_govulncheck=0; }
command -v gitleaks >/dev/null 2>&1 || { err "gitleaks не найден (bash scripts/security/install-tools.sh)"; have_gitleaks=0; }

if [ "$have_govulncheck" = 1 ]; then
  gv_version="$(govulncheck -version 2>/dev/null | sed -n 's/^Scanner: govulncheck@\(.*\)$/\1/p' | head -1)"
  info "govulncheck: ${gv_version:-unknown}"
fi
if [ "$have_gitleaks" = 1 ]; then
  info "gitleaks: $(gitleaks version 2>/dev/null | tail -1)"
fi
info "node: $(node --version 2>/dev/null) / npm: $(npm --version 2>/dev/null)"

# --- 1. Go SCA ---
if [ "$have_govulncheck" = 1 ]; then
  gv_out="$REPORT_DIR/govulncheck.txt"
  if (cd backend && govulncheck ./...) >"$gv_out" 2>&1; then
    ok "govulncheck ./... — уязвимостей, влияющих на код, нет"
  else
    err "govulncheck ./... — найдены уязвимости (отчёт: $gv_out)"
  fi
fi

# --- 2. npm audit: высокие/критичные уязвимости в графе зависимостей (блокирующая проверка) ---
if command -v npm >/dev/null 2>&1; then
  npm_out="$REPORT_DIR/npm-audit.txt"
  npm_rc=0
  (cd frontend && npm audit --audit-level=high) >"$npm_out" 2>&1 || npm_rc=$?
  if [ "$npm_rc" = 0 ]; then
    ok "npm audit (high+) — уязвимостей нет"
  else
    err "npm audit (high+) — найдены high/critical уязвимости (отчёт: $npm_out)"
  fi
else
  err "npm не найден — проверка npm audit невозможна"
fi

# --- 4. Секреты: рабочее дерево ---
if [ "$have_gitleaks" = 1 ]; then
  gl_dir_out="$REPORT_DIR/gitleaks-dir.json"
  if gitleaks dir . --config "$CONFIG" --no-banner --redact \
      --report-path "$gl_dir_out" -f json >/dev/null 2>"$REPORT_DIR/gitleaks-dir.err"; then
    ok "gitleaks dir (рабочее дерево) — секретов нет"
  else
    err "gitleaks dir (рабочее дерево) — найдены секреты (отчёт: $gl_dir_out)"
  fi

  # --- 5. Секреты: вся история git ---
  gl_git_out="$REPORT_DIR/gitleaks-git.json"
  if gitleaks git --log-opts=--all --config "$CONFIG" --no-banner --redact \
      --report-path "$gl_git_out" -f json >/dev/null 2>"$REPORT_DIR/gitleaks-git.err"; then
    ok "gitleaks git --log-opts=--all (история) — секретов нет"
  else
    err "gitleaks git --log-opts=--all (история) — найдены секреты (отчёт: $gl_git_out)"
  fi
fi

if [ "$fail" != 0 ]; then
  echo "security-audit: FAIL — см. отчёты в $REPORT_DIR/" >&2
  exit 1
fi
echo "security-audit: PASS — SCA (Go/npm) и скан секретов (дерево + история) чисто"
