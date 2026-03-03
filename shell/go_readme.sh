#!/bin/sh
# go_readme.sh — Update a Go project README with badge images.
#
# Downloads four static badge SVGs (go-reference, coverage, go-report,
# license) via badge.sh, generates a markdown snippet referencing them,
# and replaces the <!-- BADGES:START --> / <!-- BADGES:END --> section
# in the target README using mdreplace.sh.
#
# Usage:
#   ./go_readme.sh [flags]
#
# Example:
#   ./go_readme.sh -f README.md -d badges -p 85 -c green -g A+ -r green \
#     -l MIT --go-pkg github.com/thesmart/inigo --go-repo github.com/thesmart/inigo

set +x

# Resolve the directory this script lives in.
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Load getoptions library functions.
eval "$(sh "${SCRIPT_DIR}/getoptions/getoptions.sh" -)"

parser_definition() {
  setup REST help:usage -- \
    "Usage: $0 [flags]" \
    '' \
    'Update a Go project README with badge images.' \
    '' \
    'Downloads four badge SVGs (go-reference, coverage, go-report, license)' \
    'using badge.sh, generates a markdown snippet, and replaces the tagged' \
    'section <!-- BADGES:START --> ... <!-- BADGES:END --> in the README' \
    'using mdreplace.sh.' \
    '' \
    'Example:' \
    "  $0 -f README.md -d badges -p 85 -c green -g A+ -r green \\" \
    '    -l MIT --go-pkg github.com/user/repo --go-repo github.com/user/repo'
  msg -- '' 'Options:'
  param README_FILE    -f --file             -- "path to the README file to update"
  param BADGES_DIR     -d --badges-dir       -- "directory for badge SVG files (repo-relative)"
  param COVERAGE_PCT   -p --coverage-percent -- "coverage percentage without % sign (e.g. 85)"
  param COVERAGE_COLOR -c --coverage-color   pattern:"red|orange|green" -- "coverage badge color: red, orange, or green"
  param REPORT_GRADE   -g --report-grade     pattern:"A+|A|A-|B+|B|B-|C+|C|C-|D+|D|D-|F" -- "go report grade (e.g. A+, B, C-, F)"
  param REPORT_COLOR   -r --report-color     pattern:"red|orange|green" -- "go report badge color: red, orange, or green"
  param LICENSE        -l --license          -- "license identifier (e.g. MIT, Apache-2.0)"
  param GO_PKG            --go-pkg           -- "Go package import path (e.g. github.com/user/repo)"
  param GO_REPO           --go-repo          -- "GitHub repo path (e.g. github.com/user/repo)"
  param TAG            -t --tag  init:='BADGES' -- "markdown tag name (default: BADGES)"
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

_err=0

if [ -z "${README_FILE}" ]; then
  echo "error: --file is required" >&2
  _err=1
fi
if [ -z "${BADGES_DIR}" ]; then
  echo "error: --badges-dir is required" >&2
  _err=1
fi
if [ -z "${COVERAGE_PCT}" ]; then
  echo "error: --coverage-percent is required" >&2
  _err=1
fi
if [ -z "${COVERAGE_COLOR}" ]; then
  echo "error: --coverage-color is required" >&2
  _err=1
fi
if [ -z "${REPORT_GRADE}" ]; then
  echo "error: --report-grade is required" >&2
  _err=1
fi
if [ -z "${REPORT_COLOR}" ]; then
  echo "error: --report-color is required" >&2
  _err=1
fi
if [ -z "${LICENSE}" ]; then
  echo "error: --license is required" >&2
  _err=1
fi
if [ -z "${GO_PKG}" ]; then
  echo "error: --go-pkg is required" >&2
  _err=1
fi
if [ -z "${GO_REPO}" ]; then
  echo "error: --go-repo is required" >&2
  _err=1
fi

if [ "${_err}" -ne 0 ]; then
  echo "" >&2
  eval "$(getoptions_help parser_definition usage "$0")"
  usage >&2
  exit 1
fi

if [ ! -f "${README_FILE}" ]; then
  echo "error: README file not found: ${README_FILE}" >&2
  exit 1
fi

case "${COVERAGE_PCT}" in
  *[!0-9]*)
    echo "error: --coverage-percent must be a non-negative integer (e.g. 85)" >&2
    exit 1
    ;;
esac

case "${BADGES_DIR}" in
  *..*)
    echo "error: --badges-dir path must not contain '..'" >&2
    exit 1
    ;;
esac

# --- Download badges via badge.sh ---

_badge="${SCRIPT_DIR}/badge.sh"
if [ ! -f "${_badge}" ]; then
  echo "error: badge.sh not found at ${_badge}" >&2
  exit 1
fi

_fail=0

# Go reference badge (message-only, with go logo).
sh "${_badge}" \
  -o "${BADGES_DIR}/go-reference-badge.svg" \
  -m "Reference" \
  -k "91DFFB" \
  --logo go \
  --logo-color white \
  --label-color white || _fail=1

# Coverage badge.
sh "${_badge}" \
  -o "${BADGES_DIR}/coverage-badge.svg" \
  -l "coverage" \
  -m "${COVERAGE_PCT}%25" \
  -k "${COVERAGE_COLOR}" || _fail=1

# Go report badge.
sh "${_badge}" \
  -o "${BADGES_DIR}/go-report-badge.svg" \
  -l "go report" \
  -m "${REPORT_GRADE}" \
  -k "${REPORT_COLOR}" || _fail=1

# License badge.
sh "${_badge}" \
  -o "${BADGES_DIR}/license-badge.svg" \
  -l "license" \
  -m "${LICENSE}" \
  -k "blue" || _fail=1

if [ "${_fail}" -ne 0 ]; then
  echo "error: one or more badge downloads failed" >&2
  exit 1
fi

echo "badges downloaded to ${BADGES_DIR}" >&2

# --- Generate badges markdown snippet ---

_tmpmd="$(mktemp)"
trap 'rm -f "${_tmpmd}"' EXIT

_d="${BADGES_DIR}"
_p="${COVERAGE_PCT}"
_g="${REPORT_GRADE}"
_l="${LICENSE}"
_pkg="${GO_PKG}"
_repo="${GO_REPO}"

cat > "${_tmpmd}" <<EOF

[![Go Reference](${_d}/go-reference-badge.svg)](https://pkg.go.dev/${_pkg})
[![Coverage ${_p}%](${_d}/coverage-badge.svg)](https://${_repo})
[![Go Report ${_g}](${_d}/go-report-badge.svg)](https://goreportcard.com/report/${_repo})
[![License ${_l}](${_d}/license-badge.svg)](./LICENSE)

EOF

# --- Replace badges section in README via mdreplace.sh ---

_mdreplace="${SCRIPT_DIR}/mdreplace.sh"
if [ ! -f "${_mdreplace}" ]; then
  echo "error: mdreplace.sh not found at ${_mdreplace}" >&2
  exit 1
fi

sh "${_mdreplace}" \
  --tag "${TAG}" \
  --source "${README_FILE}" \
  --content "${_tmpmd}" \
  --output "${README_FILE}" || {
  echo "error: failed to update README badges section" >&2
  exit 1
}

echo "readme badges updated in ${README_FILE}" >&2
exit 0
