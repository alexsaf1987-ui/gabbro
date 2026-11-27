#!/usr/bin/env bash
# install-hooks.sh — включить версионируемые git-хуки (D-027).
# Запуск: make hooks   (обязательно один раз после клона репозитория)
set -euo pipefail
cd "$(dirname "$0")/.."

chmod +x scripts/hooks/* 2>/dev/null || true
git config core.hooksPath scripts/hooks
echo "install-hooks: OK"
echo "  core.hooksPath = $(git config --get core.hooksPath)"
echo "  активные хуки:  $(ls -1 scripts/hooks | tr '\n' ' ')"
