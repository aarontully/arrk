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

The older `arrk setup SERVICE` and `arrk check SERVICE` forms remain available.

## Service references

- [Sonarr](services/sonarr.md)
- [Radarr](services/radarr.md)
- [Prowlarr](services/prowlarr.md)
- [Seerr](services/seerr.md)
- [Plex](services/plex.md)
- [NZBGet](services/nzbget.md)

## General behavior

- Setup saves all services in one `config.json` under the arrk directory in the user's configuration directory. Run `arrk config` to migrate older per-service config files.
- On macOS and Linux, install the prebuilt app with `curl -fsSL https://raw.githubusercontent.com/aarontully/arrk/main/install.sh | sh`. On Windows PowerShell, use `irm https://raw.githubusercontent.com/aarontully/arrk/main/install.ps1 | iex`. Both installers verify the release checksum and do not need Go.
- A version tag such as `v0.1.0` triggers the [release workflow](../.github/workflows/release.yml), which builds and publishes prebuilt archives.
- API keys, Plex tokens, and NZBGet passwords are hidden when entered at prompts. Passing secrets as command-line flags may expose them in shell history or process listings.
- API responses are sanitized to redact credentials and tokens.
- Destructive commands ask before applying changes. Use `--yes` only when you intend to skip that confirmation.
- Requests use a fifteen-second timeout and do not follow redirects.
