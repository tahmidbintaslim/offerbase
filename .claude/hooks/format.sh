#!/usr/bin/env bash
# PostToolUse: format the edited file if the formatter is installed. Never fails the edit.
path=$(jq -r '.tool_input.file_path // empty')
[ -f "$path" ] || exit 0
case "$path" in
  *.go) command -v gofmt >/dev/null && gofmt -w "$path" ;;
  *.ts|*.tsx|*.js|*.jsx|*.json|*.css|*.md)
    dir=$(dirname "$path")
    # Only use the project's own prettier; never download one.
    ( cd "$dir" && npx --no-install prettier --write "$path" ) >/dev/null 2>&1 ;;
esac
exit 0
