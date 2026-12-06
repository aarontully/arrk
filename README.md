<div align="center">
  <h1>
    <img src="arrk-brand.jpeg" alt="arrk" width="700">
  </h1>
  <p><strong>A clear command line for your media stack.</strong></p>
  <p>
    <img src="https://img.shields.io/github/go-mod/go-version/aarontully/arrk?logo=go&label=go" alt="Go version">
    <img src="https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-246BCE" alt="Linux, macOS, and Windows">
  </p>
</div>

Check and manage your media services from one CLI. Commands put the service name first, and `doctor` checks every configured service.

```sh
arrk sonarr check
arrk radarr list movies --contains "dune"
arrk doctor
```

## Supported services

| Service | What you can do | Reference |
| --- | --- | --- |
| Sonarr | Check health, browse and manage series, episodes, providers, and downloads | [Sonarr commands](docs/services/sonarr.md) |
| Radarr | Check health, browse and manage movies, collections, providers, and downloads | [Radarr commands](docs/services/radarr.md) |
| Prowlarr | Check health, search indexers, and manage indexers, applications, and clients | [Prowlarr commands](docs/services/prowlarr.md) |
| Seerr | Find media, submit requests, and manage approvals | [Seerr commands](docs/services/seerr.md) |
| Plex | Browse and search libraries, inspect media, and start scans | [Plex commands](docs/services/plex.md) |
| NZBGet | Inspect queue and history, pause or resume downloads | [NZBGet commands](docs/services/nzbget.md) |

See the [command reference](docs/README.md) for shared setup and behavior.

## Install

### From source

Install the latest source version with Go:

```sh
go install github.com/aarontully/arrk@latest
arrk --help
```

Make sure Go's binary directory is on your `PATH` if your shell cannot find `arrk`.

### Prebuilt releases

The installers use the latest stable release, or fall back to the newest prerelease if no stable release is available. Set `ARRK_VERSION` to a release tag to pin a specific version. The [release workflow](.github/workflows/release.yml) builds checksummed binaries for Linux, macOS, and Windows on AMD64 and ARM64 whenever a `v*` tag is pushed.

On macOS or Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/aarontully/arrk/main/install.sh | sh
```

On Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/aarontully/arrk/main/install.ps1 | iex
```

Both installers select the matching binary, verify its SHA-256 checksum, and install it without requiring Go. Set `INSTALL_DIR` before running the installer to choose a custom location.

## Update arrk

Check the installed version with either command:

```sh
arrk version
arrk --version
```

Update the installed arrk executable to the latest stable release:

```sh
arrk update
```

Install a specific release instead:

```sh
arrk update --version v1.2.3
```

If no stable release exists, `arrk update` uses the newest prerelease. On Windows, arrk stages the verified update and replaces the executable after the current process exits.

## First run

Set up only the services you use. Setup prompts for URLs and credentials; secret values are hidden while you enter them.

```sh
arrk sonarr setup
arrk radarr setup
arrk prowlarr setup
arrk seerr setup
arrk plex setup
arrk nzbget setup
```

Check one service or run a full diagnostic:

```sh
arrk sonarr check
arrk doctor
```

## Configuration and safety

Arrk stores service settings in one `config.json` under the arrk directory in your user config folder. Run `arrk config` to consolidate older per-service files and print the shared config path. You can edit it with an editor such as `nano`. See the [configuration guide](docs/configuration.md) for the file format, platform paths, and a complete example.

Credentials are stored in that local file with owner-only permissions. Setup hides credentials entered at prompts. Read commands do not make changes; destructive commands ask for confirmation. Movie and series files stay on disk unless `--delete-files` is supplied.

## Development

```sh
go build ./...
go run . --help
```

Browse the [service command references](docs/README.md) for detailed usage.
