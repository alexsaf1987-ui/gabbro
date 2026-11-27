#!/usr/bin/env bash
# new-task.sh — создать бриф таска по шаблону и напечатать строку для реестра (D-026).
# Убирает «дрейф формата»: бриф всегда содержит все секции §51.
#
# Использование:
#   bash scripts/new-task.sh <ID> <этап> "<Название>"
# Пример:
#   bash scripts/new-task.sh 128 13 "Правки по стилям"
set -euo pipefail
cd "$(dirname "$0")/.."

id=${1:?Укажите ID из 3 цифр, например 128}
stage=${2:?Укажите номер этапа, например 13}
title=${3:?Укажите название таска в кавычках}

case "$id" in
  [0-9][0-9][0-9]) ;;
  *) echo "new-task: ID должен быть из 3 цифр (например 128)" >&2; exit 1 ;;
esac

file="docs/tasks/TASK-$id.md"
if [ -e "$file" ]; then echo "new-task: уже существует $file" >&2; exit 1; fi
if grep -qE "TASK-$id\b" docs/TASKS.md; then echo "new-task: TASK-$id уже упомянут в docs/TASKS.md" >&2; exit 1; fi

# Вырезаем «сырой» шаблон из fenced-блока ```markdown ... ``` — до ПОСЛЕДНЕГО ``` в файле
# (внутри шаблона есть вложенные ```bash, поэтому нельзя останавливаться на первом).
awk '
  /^```markdown/ { f=1; start=NR+1; next }
  f && /^```[[:space:]]*$/ { last=NR }
  f { lines[NR]=$0 }
  END { for (i=start; i<last; i++) print lines[i] }
' docs/tasks/_TEMPLATE.md \
  | sed -e "s/TASK-NNN/TASK-$id/g" \
        -e "s/<NNN>/$id/g" \
        -e "s/<N>/$stage/g" \
        -e "s/<название>/$title/g" \
        -e 's/^- \*\*Статус:\*\* TODO | READY | IN_PROGRESS | BLOCKED | FAILED | DONE$/- **Статус:** TODO/' \
  > "$file"

echo "new-task: создан $file"
echo "new-task: добавьте строку в docs/TASKS.md (в таблицу «## Этап $stage»):"
echo "| TASK-$id | $title | TODO (бриф: docs/tasks/TASK-$id.md) |"
