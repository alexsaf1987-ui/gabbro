#!/usr/bin/env bash
# install-tools.sh — идемпотентная установка инструментов security-аудита (TASK-290, D-056).
#
# Ставит:
#   * govulncheck (Go)   — в GOBIN (по умолчанию $GOPATH/bin, напр. ~/go/bin);
#   * gitleaks (бинарник GitHub Releases) — в $HOME/.local/bin;
#   * trivy (бинарник GitHub Releases)     — в $HOME/.local/bin;
#   * nmap, nikto (DAST, D-056/TASK-292)   — из apt (нужен sudo).
#   * sqlmap (SQL-инъекции, D-056/TASK-293) — из apt (нужен sudo).
#
# Бинарники НЕ пишутся в репозиторий (§35). Версии фиксированы; при необходимости
# переопределяются переменными GOVULNCHECK_VERSION / GITLEAKS_VERSION / TRIVY_VERSION
# (тогда они фиксируются в отчёте docs/SECURITY.md).
#
# Использование: bash scripts/security/install-tools.sh
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

GOVULNCHECK_VERSION="${GOVULNCHECK_VERSION:-v1.8.0}"
GITLEAKS_VERSION="${GITLEAKS_VERSION:-v8.30.1}"
TRIVY_VERSION="${TRIVY_VERSION:-v0.75.0}"
TOOLS_BIN_DIR="${SECURITY_TOOLS_BIN:-$HOME/.local/bin}"

find_go() {
  if command -v go >/dev/null 2>&1; then
    command -v go
  elif [ -x /usr/local/go/bin/go ]; then
    echo /usr/local/go/bin/go
  else
    echo "install-tools: go не найден — нужен Go для govulncheck" >&2
    return 1
  fi
}

GO="$(find_go)"
GOBIN_DIR="$("$GO" env GOBIN)"
if [ -z "$GOBIN_DIR" ]; then
  GOBIN_DIR="$("$GO" env GOPATH)/bin"
fi

install_govulncheck() {
  local bin=""
  bin="$(command -v govulncheck 2>/dev/null || true)"
  if [ -z "$bin" ] && [ -x "$GOBIN_DIR/govulncheck" ]; then
    bin="$GOBIN_DIR/govulncheck"
  fi
  local current=""
  if [ -n "$bin" ]; then
    current="$("$bin" -version 2>/dev/null | sed -n 's/^Scanner: govulncheck@\(v[0-9.]*\).*/\1/p' | head -1)"
  fi
  if [ "$current" = "$GOVULNCHECK_VERSION" ]; then
    echo "install-tools: govulncheck $GOVULNCHECK_VERSION уже установлен ($bin)"
    return 0
  fi
  echo "install-tools: устанавливаю govulncheck $GOVULNCHECK_VERSION → $GOBIN_DIR"
  GOBIN="$GOBIN_DIR" "$GO" install "golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION}"
}

install_gitleaks() {
  local bin=""
  bin="$(command -v gitleaks 2>/dev/null || true)"
  if [ -z "$bin" ] && [ -x "$TOOLS_BIN_DIR/gitleaks" ]; then
    bin="$TOOLS_BIN_DIR/gitleaks"
  fi
  local current=""
  if [ -n "$bin" ]; then
    current="$("$bin" version 2>/dev/null | tail -1)"
  fi
  if [ "$current" = "${GITLEAKS_VERSION#v}" ]; then
    echo "install-tools: gitleaks $GITLEAKS_VERSION уже установлен ($bin)"
    return 0
  fi

  local arch
  case "$(uname -m)" in
    x86_64 | amd64) arch="linux_x64" ;;
    aarch64 | arm64) arch="linux_arm64" ;;
    *)
      echo "install-tools: неподдерживаемая архитектура $(uname -m) — скачайте gitleaks вручную" >&2
      return 1
      ;;
  esac

  local ver_no_v="${GITLEAKS_VERSION#v}"
  local url="https://github.com/gitleaks/gitleaks/releases/download/${GITLEAKS_VERSION}/gitleaks_${ver_no_v}_${arch}.tar.gz"
  local tmp
  tmp="$(mktemp -d)"
  echo "install-tools: скачиваю gitleaks $GITLEAKS_VERSION ($arch)"
  curl -fsSL --retry 3 -o "$tmp/gitleaks.tar.gz" "$url"
  tar -xzf "$tmp/gitleaks.tar.gz" -C "$tmp" gitleaks
  install -d "$TOOLS_BIN_DIR"
  install -m 0755 "$tmp/gitleaks" "$TOOLS_BIN_DIR/gitleaks"
  rm -rf "$tmp"
}

install_trivy() {
  local bin=""
  bin="$(command -v trivy 2>/dev/null || true)"
  if [ -z "$bin" ] && [ -x "$TOOLS_BIN_DIR/trivy" ]; then
    bin="$TOOLS_BIN_DIR/trivy"
  fi
  local current=""
  if [ -n "$bin" ]; then
    current="$("$bin" --version 2>/dev/null | sed -n 's/^Version: *//p' | head -1)"
  fi
  if [ "$current" = "${TRIVY_VERSION#v}" ]; then
    echo "install-tools: trivy $TRIVY_VERSION уже установлен ($bin)"
    return 0
  fi

  local arch
  case "$(uname -m)" in
    x86_64 | amd64) arch="64bit" ;;
    aarch64 | arm64) arch="ARM64" ;;
    *)
      echo "install-tools: неподдерживаемая архитектура $(uname -m) — скачайте trivy вручную" >&2
      return 1
      ;;
  esac

  local ver_no_v="${TRIVY_VERSION#v}"
  local url="https://github.com/aquasecurity/trivy/releases/download/${TRIVY_VERSION}/trivy_${ver_no_v}_Linux-${arch}.tar.gz"
  local tmp
  tmp="$(mktemp -d)"
  echo "install-tools: скачиваю trivy $TRIVY_VERSION (Linux-${arch})"
  curl -fsSL --retry 3 -o "$tmp/trivy.tar.gz" "$url"
  tar -xzf "$tmp/trivy.tar.gz" -C "$tmp" trivy
  install -d "$TOOLS_BIN_DIR"
  install -m 0755 "$tmp/trivy" "$TOOLS_BIN_DIR/trivy"
  rm -rf "$tmp"
}

# nmap/nikto — DAST (TASK-292): пакеты apt, обязателен sudo на этой машине.
install_apt_pkg() {
  local pkg="$1"
  if command -v "$pkg" >/dev/null 2>&1; then
    echo "install-tools: $pkg уже установлен ($(command -v "$pkg"))"
    return 0
  fi
  if ! command -v apt-get >/dev/null 2>&1; then
    echo "install-tools: $pkg не найден и apt-get недоступен — установите вручную" >&2
    return 1
  fi
  local sudo=""
  if [ "$(id -u)" != "0" ]; then
    sudo="sudo -n"
  fi
  echo "install-tools: устанавливаю $pkg (apt-get)"
  if ! $sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "$pkg"; then
    echo "install-tools: не удалось установить $pkg (нужен sudo/apt) — установите вручную" >&2
    return 1
  fi
}

install_govulncheck
install_gitleaks
install_trivy
install_apt_pkg nmap || true
install_apt_pkg nikto || true
install_apt_pkg sqlmap || true

echo "install-tools: готово."
echo "  govulncheck: $GOBIN_DIR"
echo "  gitleaks:    $TOOLS_BIN_DIR"
echo "  trivy:       $TOOLS_BIN_DIR"
echo "  nmap/nikto:  $(command -v nmap 2>/dev/null || echo '—') / $(command -v nikto 2>/dev/null || echo '—')"
echo "  sqlmap:      $(command -v sqlmap 2>/dev/null || echo '—')"
echo "Убедитесь, что каталоги в PATH (scripts/security/*.sh добавляют их автоматически)."
