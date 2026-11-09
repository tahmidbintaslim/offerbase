#!/usr/bin/env bash
# PreToolUse: block edits to secrets, governance/CI files and existing migrations.
# Exit 2 = block and show stderr to Claude.
path=$(jq -r '.tool_input.file_path // empty')
[ -z "$path" ] && exit 0
case "$path" in
  *.env|*.env.*|*/secrets/*|*.pem|*.key)
    echo "Blocked: $path is a secret/credential file." >&2; exit 2 ;;
  */LICENSE|*/.github/workflows/*)
    echo "Blocked: $path is governance/CI. Ask the owner to approve, then edit manually." >&2; exit 2 ;;
esac
# Applied migrations are immutable: only allow creating new files under migrations/.
if [[ "$path" == */migrations/* && -f "$path" ]]; then
  echo "Blocked: $path is an existing migration. Add a new migration instead." >&2; exit 2
fi
exit 0
