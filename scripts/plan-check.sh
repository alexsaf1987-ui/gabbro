#!/usr/bin/env bash
# plan-check.sh — машинная проверка СТАДИИ ПЛАНИРОВАНИЯ (решение D-026).
# Гарантирует, что план этапа оформлен строго по инструкциям проекта, а не «на память».
#
# Проверки:
#   1) у каждого таска этапа со статусом != DONE есть бриф docs/tasks/TASK-NNN.md;
#   2) брифы не-DONE тасков содержат обязательные секции шаблона (§51);
#   3) статус в брифе совпадает со статусом в реестре (первое слово);
#   4) все упомянутые решения D-0NN существуют в DECISIONS.md;
#   5) бриф не «осиротел»: привязан к этапу в реестре ИЛИ к разделу «Отклонённые»;
#   6) каждый этап TASKS.md присутствует в DEVELOPMENT_PLAN.md и наоборот.
set -euo pipefail
cd "$(dirname "$0")/.."

fail=0
err() { echo "plan-check: FAIL — $*" >&2; fail=1; }

# --- 1..3: таски этапов -----------------------------------------------------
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
    printf "%s|%s|%s\n", stage, id, parts[1]
  }
' docs/TASKS.md)

if [ -z "$rows" ]; then
  err "не удалось разобрать TASKS.md (ожидаются «## Этап N» и таблицы «| TASK-NNN | ... | СТАТУС |»)"
fi

required_sections=(
  "## Необходимые skills"
  "## Необходимые тесты"
  "## Цель"
  "## Контекст"
  "## Разрешено изменять"
  "## Запрещено"
  "## Критерии готовности"
  "## Команды проверки"
  "## Ожидаемый результат"
  "## Отчёт"
)

while IFS='|' read -r stage id status; do
  if [ -z "$id" ]; then continue; fi
  if [ -z "$status" ]; then continue; fi
  brief="docs/tasks/$id.md"
  if [ "$status" = "DONE" ]; then continue; fi
  if [ ! -f "$brief" ]; then
    err "$id (этап $stage, статус $status) — нет брифа $brief"
    continue
  fi
  for s in "${required_sections[@]}"; do
    grep -qF "$s" "$brief" || err "$brief — нет обязательной секции «$s»"
  done
  bstat=$(grep -m1 -E '^- \*\*Статус:\*\*' "$brief" | sed -E 's/^- \*\*Статус:\*\* *//; s/[ (].*$//' || true)
  if [ -n "$bstat" ] && [ "$bstat" != "$status" ]; then
    err "$brief: статус брифа «$bstat» != статуса в реестре «$status»"
  fi
done <<< "$rows"

# --- 4: решения D-0NN существуют -------------------------------------------
mentioned=$(grep -rhoE 'D-[0-9]{3}' docs/TASKS.md docs/DEVELOPMENT_PLAN.md docs/tasks/*.md 2>/dev/null | sort -u || true)
existing=$(grep -oE '^## D-[0-9]{3}' docs/DECISIONS.md | grep -oE 'D-[0-9]{3}' | sort -u || true)
for d in $mentioned; do
  echo "$existing" | grep -qx "$d" || err "упомянуто решение $d, но в DECISIONS.md его нет"
done

# --- 5: брифы не осиротели --------------------------------------------------
rejected=$(sed -n '/^## Отклонённые/,/^## /p' docs/TASKS.md | grep -oE 'TASK-[0-9]{3}' | sort -u || true)
table_ids=$(printf '%s\n' "$rows" | awk -F'|' 'NF{print $2}' | sort -u)
for f in docs/tasks/TASK-*.md; do
  if [ ! -e "$f" ]; then continue; fi
  id=$(basename "$f" .md)
  if echo "$table_ids" | grep -qx "$id"; then continue; fi
  if echo "$rejected" | grep -qx "$id"; then continue; fi
  err "$f не привязан ни к этапу в реестре, ни к разделу «Отклонённые» TASKS.md"
done

# --- 6: этапы TASKS.md ↔ DEVELOPMENT_PLAN.md -------------------------------
st_tasks=$(grep -oE '^## Этап [0-9]+' docs/TASKS.md | grep -oE '[0-9]+$' | sort -n -u)
st_plan=$(grep -oE '^## Этап [0-9]+' docs/DEVELOPMENT_PLAN.md | grep -oE '[0-9]+$' | sort -n -u)
for s in $st_tasks; do
  echo "$st_plan" | grep -qx "$s" || err "этап $s есть в TASKS.md, но нет в DEVELOPMENT_PLAN.md"
done
for s in $st_plan; do
  echo "$st_tasks" | grep -qx "$s" || err "этап $s есть в DEVELOPMENT_PLAN.md, но нет в TASKS.md"
done

# --- 7: установлены ли git-хуки (D-027) -------------------------------------
if [ "${GABBRO_SKIP_HOOKS_CHECK:-0}" != "1" ]; then
  hp=$(git config --get core.hooksPath || true)
  if [ "$hp" != "scripts/hooks" ]; then
    err "git-хуки не установлены (core.hooksPath='${hp:-<пусто>}'). Выполните: make hooks"
  fi
fi

if [ "$fail" != "0" ]; then
  exit 1
fi
echo "plan-check: OK (брифы/статусы/решения/этапы согласованы)"
