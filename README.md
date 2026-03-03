# authority-hole

Ingest well-defined data from authorities, turning it into JSON data files.

## Installation

```sh
go install github.com/thesmart/authority-hole/cmd/...@latest
```

## Usage

```sh
# Download the IANA Language Subtag Registry
mkdir -p ./data
authority-hole download https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry ./data
# downloaded: 2a7e83db9b96b1b22...

# List all downloads
authority-hole list ./data
# CHECKSUM                                                          MIME        SIZE    DOWNLOADED        URL
# 2a7e83db9b96b1b22a0a918d7b6558ba7c2852acb7e3c448b44f8f2498a3f79e  text/plain  236489  2026-03-03 12:30  https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry

# Re-running uses cache (if server returns matching ETag/Last-Modified)
authority-hole download https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry ./data
# already cached

# Force re-download
authority-hole download --force https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry ./data
# downloaded: 2a7e83db9b96b1b22...
```

---

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development instructions.
