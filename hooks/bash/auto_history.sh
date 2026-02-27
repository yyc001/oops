# Oops auto history hook for Bash
# Usage:
#   source /path/to/hooks/bash/auto_history.sh

if [ -z "${BASH_VERSION:-}" ]; then
  return 0 2>/dev/null || exit 0
fi

__oops_last_history_id=""

__oops_precmd() {
  local exit_code=$?
  local hist_line id cmd

  hist_line="$(HISTTIMEFORMAT= history 1 2>/dev/null)"
  if [ -z "$hist_line" ]; then
    return
  fi

  id="$(printf '%s' "$hist_line" | sed -E 's/^[[:space:]]*([0-9]+).*/\1/')"
  cmd="$(printf '%s' "$hist_line" | sed -E 's/^[[:space:]]*[0-9]+[[:space:]]+//')"

  if [ -z "$id" ] || [ "$id" = "$__oops_last_history_id" ]; then
    return
  fi
  __oops_last_history_id="$id"

  case "$cmd" in
    ""|"oops hook log"*|"history"* )
      return
      ;;
  esac

  oops hook log -shell bash -cmd "$cmd" -cwd "$PWD" -exit "$exit_code" >/dev/null 2>&1 || true
}

case ";$PROMPT_COMMAND;" in
  *";__oops_precmd;"*) ;;
  *) PROMPT_COMMAND="__oops_precmd${PROMPT_COMMAND:+;$PROMPT_COMMAND}" ;;
esac
