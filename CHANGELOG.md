# Changelog

All notable changes to FFD are documented in this file.

## [Unreleased]

*Nothing Yet*

## v0.4.51

### Improved
- Fixed typos and clarified error messages in the download engine.

### Fixed
- Removed debug error messages.

## v0.4.5

### Added
- Added support for custom headers, cookies, workers, chunks, protocols, and retries to the proxy command.
- Added ETag validation for downloads.
- Added `minFileSizeToTest` to skip protocol and worker tests for files that can be downloaded within 10 seconds.

### Improved
- Improved download speed by fetching HEAD information and downloading bytes concurrently.
- Added URL normalization.
- Increased client timeout to prevent premature errors.
- Updated the config User-Agent version automatically when FFD is upgraded.
- Switched configuration format from TOML to JSON to reduce build size.
- Improved error handling in the POSIX download engine.
- Improved `testEnd` protocol test readability.
- Moved `HashUrl` from the engine package to tools.
- Separated macOS and Linux download implementations.
- Changed macOS allocation to allocate the entire file at once.

### Fixed
- Fixed CI build by using `git archive` instead of commit references.
- Fixed protocol range indexing to prevent invalid `{0, 0}` ranges.
- Fixed worker test range indexing.
- Fixed missing imports and variable references in macOS disk allocation.
- Fixed macOS file allocation types and size handling.
- Updated function arguments following protocol range changes.

## v0.4.0

### Changed

* Promoted the tested `v0.4.0-beta.2` release to stable.

## v0.4.0-beta.2

### Added

* Added Windows disk allocation support.
* Added unique filename validation to prevent filename conflicts.

### Changed

* Updated the download engine's write implementation.
* Refactored validation utilities into the `tools` package.
* Moved the `clamp` function from the scheduler to the `tools` package.
* Updated POSIX installers to skip beta releases by default and support beta installation using `--beta`.
* Removed completed download state files after successful downloads.

### Fixed

* Fixed Windows compatibility for file creation and disk allocation.
* Fixed Windows test compatibility using build tags.
* Fixed beta version detection in the installer.
* Fixed CI build directory configuration.
* Fixed the FFD download test by specifying an output filename.

### Removed

* Removed the old `validator` package.

## v0.4.0-beta.1

### Added

* Added download resume support by restoring previously downloaded chunks.
* Added persistent storage of the complete chunk plan to support resuming downloads.
* Added overwrite support for existing files.
* Added download state persistence.

### Changed

* Updated the CLI help information.
* Improved download scheduling to support resumed chunks.
* Optimized disk allocation for improved performance.
* Improved download state management and error handling.

### Fixed

* Fixed Darwin disk allocation.
* Fixed automatic worker selection.
* Fixed file existence checks during disk operations.
* Added response size validation when fetching data from a specific offset to prevent invalid chunk processing.

## v0.3.21

### Fixed
* Fixed version injection in release builds.

## v0.3.2

### Added
* Added HTTP Header support
* Added configuration file support.
* Added HTTP cookie support.

### Changed

* Improved the scheduler structure by using shared state through the Scheduler.

## v0.3.13

### Fixed

* Fixed installation of the FFD man page from release packages.

## v0.3.12

### Added

* Added proxy support.
* Added a man page for FFD.

### Changed

* Improved the command structure by splitting commands into separate files.
* Improved the scheduler structure by splitting it into separate files.

### Fixed

* Fixed version checking when GitHub release versions include the `v` prefix.
* Fixed version comparison in `ffd update` when GitHub release tags include the `v` prefix.

## v0.3.11

### Performance

* Added protocol availability checks to avoid attempting unsupported protocols.

## v0.3.1

### Added

* Added CLI version information.
* Added request logging to the proxy.

### Changed

* Improved the CLI user experience and command behavior.

## v0.3.0 - Network Optimization Update

### Added

* Added protocol selection to the CLI.
* Added automatic HTTP protocol testing.
* Added HTTP/3 support.
* Added preferred protocol selection.
* Added dynamic worker selection for improved download performance.

### Changed

* Optimized the HTTP transport layer.
* Improved range splitting and replaced duplicate range-splitting logic with a shared implementation.
* Refactored the scheduler and download pipeline to simplify protocol and worker management.
* Moved the HTTP client from the engine/server layer into the scheduler.

### Fixed

* Fixed automatic protocol selection by correctly using `0` as the auto-selection value.

## v0.2.0

### Added

* Added the `ffd proxy` command.
* Added an accelerated forward proxy for faster request forwarding.
* Added a Windows PowerShell installation script.

### Changed

* Improved chunk processing by streaming chunks through channels.
* Updated the engine to write downloaded chunks more efficiently.
* Improved the installation script to use the repository variable.

## v0.1.13

### Added

* Added an installer script for Unix-based systems.

### Performance

* Improved download scheduling with a worker pool.

## v0.1.12

### Added

* Added automatic retries for failed downloads.

### Changed

* Improved HTTP transport configuration for better download performance.

### Fixed

* Added validation for HTTP response status codes to prevent invalid responses from being processed.

## v0.1.1

### Fixed

* Fixed platform-specific builds by adding the required build tags.
