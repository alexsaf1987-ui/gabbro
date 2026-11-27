#!/usr/bin/env bash
# docs-check.sh — автоматическая проверка консистентности управленческих файлов.
# Смысл: этап не может быть «выполнен, но не зафиксирован» (или наоборот), а блок
# «Продолжение с новой сессии» не может устареть (он безномерный).
# Проверки описаны в docs/DEVELOPMENT_PLAN.md («Закрытие этапа»), решение D-011.
set -euo pipefail
cd "$(dirname "$0")/.."

fail=0
err() { echo "docs-check: FAIL — $*" >&2; fail=1; }

# 1. Таски по этапам из TASKS.md: "<этап> <ID> <СТАТУС>"
rows=$(awk -F'|' '
  /^## Этап [0-9]+/ {
    stage = $0
    sub(/^## Этап /, "", stage)
    sub(/[^0-9].*$/, "", stage)
    next
  }
  /^\| *TASK-[0-9]+ *\|/ {
    id = $2; gsub(/ /, "", id)
    status = $4
    gsub(/^ +| +$/, "", status)
    split(status, parts, " ")
    printf "%s %s %s\n", stage, id, parts[1]
  }
' docs/TASKS.md)

if [ -z "$rows" ]; then
  err "не удалось разобрать TASKS.md (ожидаются секции «## Этап N» и таблицы «| TASK-NNN | ... | СТАТУС |»)"
fi

# 2. Номера этапов, помеченных «ЗАКРЫТ» в DEVELOPMENT_PLAN.md
closed=$(grep -oE '^## Этап [0-9]+.*ЗАКРЫТ' docs/DEVELOPMENT_PLAN.md | grep -oE '[0-9]+' | sort -u || true)

# 3. Согласованность «таски ↔ закрытие этапа»
for stage in $(echo "$rows" | awk '{print $1}' | sort -un); do
  total=$(echo "$rows" | awk -v s="$stage" '$1 == s' | wc -l | tr -d ' ')
  done_n=$(echo "$rows" | awk -v s="$stage" '$1 == s && $3 == "DONE"' | wc -l | tr -d ' ')
  is_closed=0
  echo "$closed" | grep -qx "$stage" && is_closed=1

  if [ "$is_closed" = "1" ] && [ "$done_n" != "$total" ]; then
    err "Этап $stage помечен ЗАКРЫТ, но DONE только $done_n/$total тасков (TASKS.md)"
  fi
  if [ "$is_closed" = "0" ] && [ "$total" -gt 0 ] && [ "$done_n" = "$total" ]; then
    err "все $total тасков этапа $stage — DONE, но этап не помечен «✅ ЗАКРЫТ <дата>» в DEVELOPMENT_PLAN.md"
  fi
done

# 4. Блок «Продолжение с новой сессии»: безномерный + ссылается на реестр
cont=$(awk '/^## Продолжение с новой сессии/{f=1;next} /^## /{f=0} f' docs/CHANGELOG.md)
if ! echo "$cont" | grep -q 'docs/TASKS.md'; then
  err "CHANGELOG «Продолжение с новой сессии»: нет ссылки на docs/TASKS.md (источник истины о состоянии)"
fi
if echo "$cont" | grep -qE 'Этап [0-9]'; then
  err "CHANGELOG «Продолжение с новой сессии» содержит номер этапа — блок обязан быть безномерным (иначе устаревает)"
fi

if [ "$fail" != "0" ]; then
  exit 1
fi
echo "docs-check: OK (этапы согласованы; continuation-блок безномерный)"
