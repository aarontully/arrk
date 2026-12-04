# arrk

`arrk` is a command-line tool for checking and managing a home media stack. Commands put the service first, so the target stays clear:

```sh
arrk sonarr check
arrk radarr list movies --contains "dune"
arrk doctor
```

## Services

| Service | Main command areas | Command reference |
| --- | --- | --- |
| Sonarr | Series, episodes, root folders, queue, providers, history, tasks | [Sonarr](docs/services/sonarr.md) |
| Radarr | Movies, collections, root folders, queue, providers, history, tasks | [Radarr](docs/services/radarr.md) |
| Prowlarr | Indexers, applications, download clients, search, history, tasks | [Prowlarr](docs/services/prowlarr.md) |
| Seerr | Requests, users, issues, discovery, request approval | [Seerr](docs/services/seerr.md) |
| Plex | Libraries, recent media, search, library scans | [Plex](docs/services/plex.md) |
| NZBGet | Queue, history, status, settings, pause/resume | [NZBGet](docs/services/nzbget.md) |

Browse the [command reference index](docs/README.md) for setup, shared behavior, and all service pages.

## Install

On macOS or Linux, install the latest prebuilt version directly:

```sh
curl -fsSL https://raw.githubusercontent.com/aarontully/arrk/main/install.sh | sh
arrk --help
```

The script detects your operating system and processor, downloads the matching release archive, verifies its SHA-256 checksum, and installs `arrk` to `~/.local/bin`. It does not require Go. Set `INSTALL_DIR` to choose a different location. Add that directory to your `PATH` if the script says the command cannot be found.

On Windows, run this in PowerShell:

```powershell
irm https://raw.githubusercontent.com/aarontully/arrk/main/install.ps1 | iex
arrk --help
```

The PowerShell installer downloads and verifies the matching Windows archive, installs it under your user profile, and adds the install folder to your user `PATH`. Set `$env:INSTALL_DIR` first to choose a different location.

To build from a local checkout instead:

```sh
go install .
arrk --help
```

Pushing a version tag such as `v0.1.0` runs the [release workflow](.github/workflows/release.yml), which builds Linux, macOS, and Windows archives for AMD64 and ARM64 and publishes them with checksums.

## First run

Set up each service you want to use. Setup prompts for the URL and required credentials; secret values are entered without echo.

```sh
arrk sonarr setup
arrk radarr setup
arrk prowlarr setup
arrk seerr setup
arrk plex setup
arrk nzbget setup
```

Then check one service or run a full diagnostic:

```sh
arrk sonarr check
arrk doctor
```

You can provide setup values with lowercase flags such as `--url` and `--api`, but secrets passed on the command line can appear in shell history and process listings. The hidden prompts are safer.

## Configuration

Service settings are stored in one `config.json` under the arrk folder in your user config directory. Run `arrk config` to consolidate older per-service files and print the shared file's path. Open it with an editor such as `nano`; setup updates only the selected service section. The file contains credentials and is written with owner-only permissions.

## Safety

Read commands do not change services. Delete commands ask for confirmation; `--yes` skips the prompt where supported. Movie and series files remain on disk unless `--delete-files` is supplied. See the relevant service reference for exact command behavior.

## Project layout

- `internal/app` contains the Cobra command tree and service operations.
- `internal/connection` contains API clients.
- `internal/doctor/<service>` contains service-specific health checks.
- `docs/services` contains the service command references.
