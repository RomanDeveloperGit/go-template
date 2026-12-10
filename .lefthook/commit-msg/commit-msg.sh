#!/usr/bin/env bash
set -euo pipefail
# Проверяет сообщение коммита по Conventional Commits.
# $1 — путь к файлу сообщения, его передаёт lefthook.

readonly types='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'
readonly header_regex="^($types)(\([a-z0-9._*/-]+\))?!?: .+"

fail() {
  cat >&2 <<EOF
Сообщение коммита не соответствует Conventional Commits:
  <type>(<scope>)!: <описание>

Примеры:
  feat(auth): add refresh token
  fix: handle nil logger
  chore(deps)!: bump go version

Типы: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert
EOF
  exit 1
}

# git подставляет в файл шаблон — комментарии и пустые строки отбрасываем
message="$(sed -e '/^#/d' -e '/^[[:space:]]*$/d' "$1")"

# сообщения, которые git формирует сам, не проверяем
case "$message" in
  "Merge "* | "Revert \""* | "fixup! "* | "squash! "* | "amend! "*) exit 0 ;;
esac

header="${message%%$'\n'*}"

if ! [[ "$header" =~ $header_regex ]]; then
  fail
fi
