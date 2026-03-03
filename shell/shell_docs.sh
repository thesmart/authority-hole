#!/bin/sh
#
# shell_docs.sh — Generate markdown documentation for all shell scripts.
#
# Finds all executable .sh files in the shell directory (excluding libraries),
# and outputs markdown with each script's --help text.
#
# Usage:
#   ./shell_docs.sh [flags]
#
# Example:
#   ./shell_docs.sh > docs/shell.md

set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Load getoptions library functions.
eval "$(sh "${SCRIPT_DIR}/getoptions/getoptions.sh" -)"

parser_definition() {
  setup REST help:usage -- \
    "Usage: $0 [flags]" \
    '' \
    'Generate markdown documentation for all shell scripts.' \
    '' \
    'Finds all executable .sh files in the shell directory (excluding libraries),' \
    'and outputs markdown with each script path as a heading and --help output' \
    'as a code block.' \
    '' \
    'Example:' \
    "  $0 > docs/shell.md"
  msg -- '' 'Options:'
  disp :usage -h --help
}

# Check for --help first.
for _arg in "$@"; do
  case "${_arg}" in
    -h|--help) eval "$(getoptions_help parser_definition usage "$0")"; usage; exit 0 ;;
  esac
done

eval "$(getoptions parser_definition parse "$0")"
parse "$@"
eval "set -- $REST"

# --- Main ---

echo "# Shell Scripts"
echo ""
echo "This document is auto-generated. Run \`task shell:docs\` to regenerate."
echo ""

# Find all .sh files in SCRIPT_DIR, excluding getoptions directory
for script in "${SCRIPT_DIR}"/*.sh; do
  [ -f "$script" ] || continue
  [ -x "$script" ] || continue

  # Skip this script itself to avoid recursion issues
  [ "$script" = "${SCRIPT_DIR}/shell_docs.sh" ] && continue

  # Get relative path from repo root
  _relpath="shell/$(basename "$script")"

  echo "## ${_relpath}"
  echo ""
  echo '```'
  "$script" --help 2>&1 || true
  echo '```'
  echo ""
done

exit 0
