# Changelog

Notable changes to docv are documented here.

## Unreleased

## 0.1.0

### Added

- Browse a package's documentation files and subdirectories from the reader.
- Read UTF-8 plain text, including README and license files, in the reader.
- Open gzip, bzip2 and XZ documents without extracting them to disk.
- Read man pages and navigate between nodes of single-file GNU Info manuals.
- Resume reading from the last position and bookmark sections in Markdown and man pages.

### Changed

- Document supported formats, size limits and the boundaries of offline reading.
- Package Linux `amd64` and `arm64` builds with GoReleaser, version metadata,
  third-party notices and SHA-256 checksums.

## 0.1.0-alpha.1 - 2026-12-31

### Added

- Browse and search installed documentation in the local web catalog.
- Save favorite and recent packages and switch between light and dark themes.
- Read Markdown with syntax highlighting and open local HTML in an isolated frame.
- Download preview builds for Linux `amd64` and `arm64` with SHA-256 checksums.
