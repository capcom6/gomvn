# Changelog

All notable user-visible changes to GoMVN are documented in this file.

## [Unreleased]

### Bug Fixes

- **Clear startup error when SQLite is selected without CGO** — Binaries built with `CGO_ENABLED=0`, including published release archives and container images, now stop at startup with `CGO is required for the sqlite driver` and a hint to rebuild with `CGO_ENABLED=1` or switch `database.driver` to `mysql` or `postgres`, instead of failing inside the SQLite driver

## [0.4.11] - 2026-09-29

### Maintenance

- Building from source now requires Go 1.26 or newer (upgraded from Go 1.25)

## [0.4.10] - 2026-07-22

### New Features

- **AWS credential-chain authentication** — S3 storage can now use the AWS SDK default credential chain when `login` and `password` are omitted from the GoMVN configuration

### Bug Fixes

- **Complete S3 listings** — Repository and artifact browsing now follows every S3 list-objects page instead of stopping after the first 1,000 matching keys
