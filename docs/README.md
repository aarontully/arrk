# arrk command reference

Use the service name immediately after `arrk`. Run `arrk --help` for top-level commands or `arrk SERVICE --help` for a service's command groups.

Flags use lowercase names, for example `--url`, `--api`, and `--quality-profile`.

## Commands shared by services

| Command | What it does |
| --- | --- |
| `arrk SERVICE setup` | Save connection details for one service. Missing values are requested interactively. |
| `arrk SERVICE check` | Check one configured service. Sonarr, Radarr, and Prowlarr also report native health findings. |
| `arrk doctor` | Check every configured service. |
| `arrk config` | Consolidate existing settings into the shared config file and print its path. |
| `arrk version` / `arrk --version` | Print the installed arrk version. |
| `arrk update` | Update the arrk executable to the latest stable release. |
| `arrk update --version TAG` | Install a specific arrk release, such as `v1.2.3`. |

The older `arrk setup SERVICE` and `arrk check SERVICE` forms remain available.

## Service references

- [Sonarr](services/sonarr.md)
- [Radarr](services/radarr.md)
- [Prowlarr](services/prowlarr.md)
- [Seerr](services/seerr.md)
- [Plex](services/plex.md)
- [NZBGet](services/nzbget.md)

## Configuration

- [Config file guide](configuration.md): file location, format, service credentials, and manual editing.

## General behavior

- Setup saves all services in one `config.json` under the arrk directory in the user's configuration directory. Run `arrk config` to migrate older per-service config files.
- On macOS and Linux, install the prebuilt app with `curl -fsSL https://raw.githubusercontent.com/aarontully/arrk/main/install.sh | sh`. On Windows PowerShell, use `irm https://raw.githubusercontent.com/aarontully/arrk/main/install.ps1 | iex`. Both installers verify the release checksum and do not need Go.
- A version tag such as `v0.1.0` triggers the [release workflow](../.github/workflows/release.yml), which builds and publishes prebuilt archives.
- `arrk update` downloads the matching release archive and verifies its SHA-256 checksum before replacing the executable. If no stable release is available, it uses the latest prerelease.
- Use `arrk SERVICE update ...` to change a resource in a media service; `arrk update` without a service updates arrk itself.
- API keys, Plex tokens, and NZBGet passwords are hidden when entered at prompts. Passing secrets as command-line flags may expose them in shell history or process listings.
- API responses are sanitized to redact credentials and tokens.
- Destructive commands ask before applying changes. Use `--yes` only when you intend to skip that confirmation.
- Requests use a fifteen-second timeout and do not follow redirects.
