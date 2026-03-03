#!/bin/sh
#
# go_coverage.sh — Run Go tests with coverage analysis.
#
# Runs go tests and coverage analysis for a Go repository. Outputs the
# percentage of statements covered (without percent sign) to stdout as a
# single line. Emits the full coverage report to stderr.
#
# No artifacts are left behind in the repo folder.
#
# Usage:
#   ./go_coverage.sh [flags]
#
# Example:
#   ./go_coverage.sh -r ./my-go-project

set +x

# Resolve the directory this script lives in.
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Load getoptions library functions.
eval "$(sh "${SCRIPT_DIR}/getoptions/getoptions.sh" -)"

parser_definition() {
  setup REST help:usage -- \
    "Usage: $0 [flags]" \
    '' \
    'Run Go tests with coverage analysis. Outputs the coverage percentage' \
    'to stdout (without the percent sign). The full coverage report and' \
    'test output are emitted to stderr.' \
    '' \
    'No artifacts are left behind in the repo folder.' \
    '' \
    'Example:' \
    "  $0 -r ./my-go-project"
  msg -- '' 'Options:'
  param REPO   -r --repo init:='.' -- "path to the Go repository (default: .)"
  disp  :usage -h --help
}

# Check for --help first, before any other parsing.
for _arg in "$@"; do
  case "${_arg}" in
    -h|--help) eval "$(getoptions_help parser_definition usage "$0")"; usage; exit 0 ;;
  esac
done

eval "$(getoptions parser_definition parse "$0")"
parse "$@"
eval "set -- $REST"

# --- Validation ---

# Resolve to absolute path.
_repo="$(cd "${REPO}" 2>/dev/null && pwd)" || {
  echo "error: directory '${REPO}' does not exist" >&2
  exit 1
}

# Validate it looks like a Go module.
if [ ! -f "${_repo}/go.mod" ]; then
  echo "error: no go.mod found in '${_repo}'" >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "error: go is required but not found in PATH" >&2
  exit 1
fi

# --- Run coverage ---

# Use a temp file outside the repo for the coverage profile.
_coverprofile="$(mktemp)"
trap 'rm -f "${_coverprofile}"' EXIT

# Run tests with coverage, redirecting test output to stderr.
go test -C "${_repo}" -coverprofile="${_coverprofile}" ./... >&2
if [ ! -s "${_coverprofile}" ]; then
  echo "error: go test failed or produced no coverage data" >&2
  exit 1
fi

# Generate the full coverage report to stderr.
_report="$(go tool cover -func="${_coverprofile}")"
echo "${_report}" >&2

# Extract the total coverage percentage.
_total_line="$(echo "${_report}" | grep '^total:')"
if [ -z "${_total_line}" ]; then
  echo "error: could not find total coverage in report" >&2
  exit 1
fi

# Pull the percentage value and strip the percent sign.
_pct="$(echo "${_total_line}" | awk '{print $NF}' | tr -d '%')"
echo "${_pct}"
exit 0
