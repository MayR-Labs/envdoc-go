# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.1] - 2026-12-28

### Security
- Updated `golang.org/x/crypto` to v0.59.0, which fixes published vulnerabilities in its SSH packages. envdoc only uses the library's PBKDF2 package, so earlier releases were not affected. Existing encrypted files still decrypt.

### Changed
- Installing with `go install` or building from source needs Go 1.26 or later.

## [1.1.0] - 2026-12-21

### Security
- **Stronger encryption.** `envdoc encrypt` now uses AES-256-GCM and 600,000 PBKDF2 iterations, up from AES-256-CBC and 10,000. Passwords are harder to guess, and a modified file no longer decrypts. Files encrypted by earlier versions still decrypt, with a reminder to encrypt them again. Earlier versions can't read files encrypted by this one.

### Fixed
- A truncated encrypted file gives an error instead of crashing `envdoc decrypt`.

### Added
- Install with Homebrew, Scoop or winget. See the README for the commands.
- `go install github.com/MayR-Labs/envdoc-go/cmd/envdoc@latest`, which installs the binary as `envdoc`.
- Windows ARM64 binaries, and an archive for every platform with the licence, README and changelog.
- `envdoc --version`.

### Changed
- Binaries built with `go install` report the version they were built from in `envdoc --version`.
- The install script verifies the download's SHA-256 checksum.

## [0.1.0] - 2025-10-27

### Added
- Initial release of envdoc
- `create-example` command to generate example files from .env files
- `create-schema` command to generate JSON schemas from .env files
- `arrange` command to sort and group environment variables
- `audit` command to find duplicate keys in .env files
- `compare` command to compare keys across multiple .env files
- `sync` command to synchronize keys across multiple .env files
- `base64` command for encoding/decoding files
- `hash` command to generate SHA256 hashes
- `encrypt` command for AES-256 encryption with PBKDF2
- `decrypt` command for decrypting encrypted files
- `to` command to convert .env to JSON/YAML
- `from` command to convert JSON/YAML to .env
- `validate` command to validate .env files against JSON schemas
- `doctor` command to audit all .env files in current directory
- `engineer` command to sync and arrange all .env files
- `version`, `documentation`, `license`, `changelog`, and `authors` commands
- Interactive prompts using survey
- PIN-based confirmation for destructive operations
- Comprehensive markdown reports with table of contents
- Clipboard integration for copying reports and hashes
- Installation script (install.sh) for easy setup
- GitHub Actions workflow for automated releases
- Cross-platform support (Linux, macOS, Windows)
- Multi-architecture support (AMD64, ARM64)

[unreleased]: https://github.com/MayR-Labs/envdoc-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/MayR-Labs/envdoc-go/releases/tag/v0.1.0
