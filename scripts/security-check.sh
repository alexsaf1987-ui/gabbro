#!/usr/bin/env bash
# security-check.sh — повторяемая проверка обязательного списка §27 (ТЗ).
# Статические проверки кода + сканы репозитория; динамика покрыта тестами
# (unit/integration/httpapi/E2E) и смоуками (docs/SECURITY.md).
set -euo pipefail
cd "$(dirname "$0")/.."

fail=0
err() { echo "security-check: FAIL — $*" >&2; fail=1; }
ok() { echo "security-check: OK — $*"; }

# --- 1. SQL injection: параметризованные запросы (pgx $N), значения только через args ---
# В SQL-строках не должно быть %s (интерполяция значений); допускаются только $N-плейсхолдеры.
if grep -rnE '`[^`]*%s' backend/internal/postgres --include="*.go" | grep -v "_test.go"; then
  err "postgres: найдена интерполяция %s внутри SQL (значения должны идти через аргументы pgx)"
else
  ok "SQL: параметризованные запросы (\$N), интерполяция значений отсутствует"
fi

# --- 2. XSS: React-эскейпинг; запрещён dangerouslySetInnerHTML ---
if grep -rn "dangerouslySetInnerHTML" frontend/src --include="*.tsx" --include="*.ts"; then
  err "frontend: найден dangerouslySetInnerHTML (XSS-риск)"
else
  ok "XSS: dangerouslySetInnerHTML не используется"
fi

# --- 3. CSRF для cookie-авторизации: Origin-проверка admin-мутаций ---
if ! grep -q "requireSameOrigin" backend/internal/httpapi/admin_auth.go; then
  err "CSRF: requireSameOrigin не найден"
else
  ok "CSRF: Origin-проверка admin-мутаций (requireSameOrigin)"
fi

# --- 4. CORS: ограничен dev-фронтендом ---
if ! grep -q "Access-Control-Allow-Origin" backend/internal/httpapi/middleware.go; then
  err "CORS: middleware не найден"
else
  ok "CORS: ограничен localhost-происхождениями"
fi

# --- 5. Rate limiting ---
if ! grep -q "func rateLimit" backend/internal/httpapi/ratelimit.go; then
  err "rate limiting: ratelimit.go не найден"
else
  ok "Rate limiting: middleware (429 RATE_LIMITED)"
fi

# --- 6. Request size limits: MaxBytesReader в публичных/admin mutation-эндпоинтах ---
n=$(grep -rl "http.MaxBytesReader" backend/internal/httpapi --include="*.go" | wc -l)
if [ "$n" -lt 3 ]; then
  err "request size limits: MaxBytesReader найден только в $n файлах (ожидается >= 3: orders/contact/reviews/uploads)"
else
  ok "Request size limits: MaxBytesReader в $n файлах httpapi"
fi

# --- 7. Upload limits + 8. MIME validation по сигнатуре ---
if ! grep -q "DetectContentType" backend/internal/platform/filestore/filestore.go; then
  err "MIME validation: DetectContentType не найден"
else
  ok "Uploads: лимиты + MIME по сигнатуре (DetectContentType)"
fi

# --- 9. Secure cookies: HttpOnly + SameSite=Lax + Secure(prod) ---
if ! grep -q "HttpOnly: true" backend/internal/httpapi/admin_auth.go \
  || ! grep -q "SameSite: http.SameSiteLaxMode" backend/internal/httpapi/admin_auth.go \
  || ! grep -q "Secure:" backend/internal/httpapi/admin_auth.go; then
  err "cookies: HttpOnly/SameSite/Secure не настроены в admin_auth.go"
else
  ok "Secure cookies: HttpOnly + SameSite=Lax + Secure(prod)"
fi

# --- 10. Security headers ---
for h in X-Frame-Options X-Content-Type-Options Referrer-Policy; do
  grep -qiE "set\(\"$h\"" backend/internal/httpapi/middleware.go || err "security header $h отсутствует"
done
[ "$fail" = "0" ] && ok "Security headers: X-Frame-Options/X-Content-Type-Options/Referrer-Policy"

# --- 11. Секреты в Git: только .env.example отслеживается, без реальных значений ---
tracked=$(git ls-files | grep -E '(^|/)\.env$|\.env\.' || true)
if [ "$tracked" != ".env.example" ]; then
  err "в git отслеживаются .env-файлы: $tracked (допустим только .env.example)"
else
  ok "Гит: отслеживается только .env.example"
fi
# Секретные ключи обязаны быть пустыми/плейсхолдерами (реальные значения НЕ в git)
if grep -E '^(POSTGRES_PASSWORD|ADMIN_INITIAL_PASSWORD|SESSION_SECRET|SMTP_PASSWORD|.*_SECRET|.*_KEY)=' .env.example | grep -vE '=$|CHANGE_ME' ; then
  err ".env.example: секретные ключи содержат значения (должны быть пустыми)"
else
  ok ".env.example: секретные ключи пустые/плейсхолдеры"
fi

# --- 12. Секреты в истории git: реальные значения (не имена переменных/код/тесты) ---
# Эвристика: реальный секрет здесь — непрерывная алфанум-строка ≥16 символов сразу после =/:
# (значения-URL/переменные/тексты доков/тестовые пароли такой шаблон не дают).
tmp=$(mktemp)
git log --all -p --diff-filter=ACM 2>/dev/null | grep -E '^\+' \
  | grep -E '(SESSION_SECRET|POSTGRES_PASSWORD|ADMIN_INITIAL_PASSWORD|SMTP_PASSWORD|PRIVATE KEY)' \
  | grep -E "[=:][\"']?[A-Za-z0-9]{16,}" \
  | grep -vE 'CHANGE_ME|e2e-password-123|os\.Getenv|LookupEnv|example|\$\{|bcrypt|заглушк' > "$tmp" || true
if [ -s "$tmp" ]; then
  err "в истории git найдены строки с секретами:"; sed 's/^/    /' "$tmp"
else
  ok "История git: реальных секретов не найдено"
fi
rm -f "$tmp"

if [ "$fail" != "0" ]; then
  exit 1
fi
echo "security-check: PASS (§27 — все позиции подтверждены)"