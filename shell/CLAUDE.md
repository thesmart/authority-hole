# Shell Scripts

This directory stores shell scripts used by the project.

## How to discover and use

The get a menu of scripts, run:

```sh
ls *.sh
```

To learn a script run:

```sh
./path/to/script.sh --help
```

**IMPORTANT:** Use `--help` to learn what a script does and how to use it. If explicitly asked to
read or edit a script, only then should you read it.

## Rules for writing shell

Shell scripts should be executable `sh` (not `bash` or `zsh`, etc.):

- ALWAYS be idempotent (safe to run multiple times, same result)
- ALWAYS include basic documentation at the top of the `.sh` file
- ALWAYS check `--help` options first, so that it works even if there are required flags
  - Should always include a basic summary of what the script does
- ALWAYS exit with code 0 on success, non-zero on failure
- ALWAYS use [getoptions](./getoptions/CLAUDE.md) for parameter parsing
- ALWAYS resolve the directory a script lives for sourcing other scripts:
  `SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"`
- NEVER modify files unless explicitly intended
- PREFER scripts that are focused on specific tasks and composable
- AVOID scripts that try to do too much, consider breaking tasks into focused pieces
- Provide clear error messages
- Assume relative path parameters are relative to CWD
- Validate all file/dir path parameters for safety
- Set `+x` option on executable scripts

## Verification

ALWAYS verify that shell scripts work as intended:

- Create temporary input files and target temporary output directories
- Use `--dry-run` features, if they exist (don't create this unless it's helpful)
- Call `--help` and ensure that help works and includes description of itself, it's purpose, and
  references for all flags, inputs, and outputs

## Documentation

AFTER ADDING / REMOVING shell tools, keep the list of shell tools in
[`CONTRIBUTING.md`](/CONTRIBUTING.md) up to date.
