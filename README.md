# arrk

`arrk` checks and diagnoses a Servarr and media server stack, and provides explicit management commands for supported services. Read commands are read-only; destructive changes ask for confirmation.

## Supported services

Sonarr, Radarr, Prowlarr, Seerr, Plex, and NZBGet are supported. Each service has separate setup and check handling for its own API and authentication.

```sh
arrk sonarr setup
arrk radarr setup -Url 192.168.0.84:7878
arrk prowlarr setup
arrk seerr setup
arrk plex setup
arrk nzbget setup

arrk sonarr check
arrk sonarr list series
arrk sonarr list series --name "Young ones"
arrk sonarr list series --contains "young"
arrk sonarr show series 12
arrk sonarr search library "Young Ones"
arrk sonarr list root-folders
arrk sonarr list queue
arrk sonarr list indexers
arrk sonarr list download-clients
arrk sonarr list blocklist
arrk sonarr list tasks
arrk sonarr configure root-folder /data/media/tv
arrk sonarr configure tag Anime
arrk sonarr update series 12 --monitored=false
arrk sonarr update indexer 3 --enabled=false
arrk sonarr trigger search series 12
arrk sonarr trigger scan series 12
arrk sonarr delete series 12
arrk radarr check
arrk radarr list movies
arrk prowlarr list indexers
arrk prowlarr list applications
arrk prowlarr search "Dune Part Two"
arrk seerr list requests
arrk seerr list issues
arrk seerr search "Dune Part Two"
arrk seerr add request movie --media-id 693134
arrk seerr update request 12 --status=approve
arrk plex list libraries
arrk plex search "Dune"
arrk plex trigger scan library 2
arrk nzbget list queue
arrk nzbget list history
arrk nzbget trigger pause download
arrk doctor   # checks every configured service
arrk config   # consolidate config and print its path
```

The service name comes immediately after `arrk`, so each command makes its target clear. The older `arrk setup SERVICE` and `arrk check SERVICE` forms still work.

`setup` prompts for the URL and any required credentials you omit. API keys, Plex tokens, and NZBGet passwords are entered without echo. A URL without a scheme defaults to `http://`. You can also pass `-Api`, `-Token`, `-Username`, and `-Password` for non-interactive setup.

Passing credentials as command arguments can expose them in shell history and to other local processes. Prefer the hidden prompts for keys, tokens, and passwords.

All services are stored in one `config.json` under the arrk folder in your user config directory. Run `arrk config` to merge existing service files into it and print the path, then open that path in an editor such as `nano`. Setup updates only that service's section and keeps the other sections. Credentials remain plain text with owner-only file permissions. For example:

```json
{
  "sonarr": {
    "url": "http://sonarr-host:8989",
    "api_key": "SONARR_API_KEY"
  },
  "radarr": {
    "url": "http://radarr-host:7878",
    "api_key": "RADARR_API_KEY"
  },
  "plex": {
    "url": "http://plex-host:32400",
    "token": "PLEX_TOKEN"
  }
}
```

Existing per-service files are read as migration fallbacks and left in place. Once the shared file exists, it is the source of truth; editing or removing a section there takes effect directly.

Sonarr also accepts environment overrides:

```sh
export ARRK_SONARR_URL='http://sonarr-host:8989'
read -s "ARRK_SONARR_API_KEY?Sonarr API key: "; echo
export ARRK_SONARR_API_KEY
```

## Sonarr and Radarr management

- `SERVICE check` diagnoses that app's status. Sonarr, Radarr, and Prowlarr also report native health findings. `doctor` checks every configured service.
- `sonarr list` and `radarr list` cover their libraries, queue/downloads, indexers, download clients, root folders, blocklist, logs, tasks, history, updates, tags, and host settings. Radarr also lists collections. Sensitive values in returned settings and API records are redacted. The `events` spelling is retained as an alias for `history`.
- `sonarr list series --name NAME` matches the full series name, case-insensitively. `--contains TEXT` matches a case-insensitive substring. Use one filter at a time. `--name-contains` remains an alias for `--contains`.
- `SERVICE show RESOURCE ID` returns detailed app data. Sonarr series include episodes and history; Radarr movies include history and movie files; Radarr collections are also supported. The Arr APIs do not provide movie/series credits in these responses.
- `SERVICE search library QUERY` searches the configured library. Radarr also supports `search collections QUERY`. Manual release lookups use `radarr search releases movie ID` or `sonarr search releases episode ID`.
- `SERVICE add` adds a movie or series from its TMDB/TVDB ID. Supply `--root-folder PATH` and `--quality-profile ID`; Sonarr can also accept `--language-profile ID`. `--search` starts the initial search.
- `SERVICE configure root-folder PATH` and `configure tag LABEL` add those entries. Configure indexers and download clients with an app-specific JSON object using `--json FILE`.
- `SERVICE update RESOURCE ID` changes monitoring, provider enablement, or a tag label. Use `--json FILE` to update other fields; arrk merges those fields with the existing record before sending it.
- `SERVICE delete RESOURCE ID` removes supported library, queue, indexer, download-client, root-folder, tag, and blocklist entries. Deletes require confirmation unless `--yes` is supplied. Movie/series files stay on disk unless `--delete-files` is set. Queue downloads are removed from the client only with `--remove-from-client`.
- `SERVICE trigger search|refresh|scan RESOURCE ID` runs the relevant movie/series task. `trigger task TASK-NAME` runs a listed scheduled task.
- Host settings redact API keys and other credentials; arrk does not print stored tokens or API keys.
- `prowlarr list` shows indexers, indexer status, applications, download clients, tags, logs, tasks, history, updates and host settings. Configure or update indexers and applications with JSON objects; search queries Prowlarr's indexers. API keys and provider credentials are redacted.
- `seerr list` shows requests, users, issues and settings. Search discovers movies and shows; `add request` submits a request by TMDB ID, with an optional TVDB ID for TV, and `update request` approves or declines a pending request. User tokens and credentials are redacted.
- `plex list libraries` and `list recent` show library sections and recently added items. Search queries the Plex library; `trigger scan library ID` starts a library scan. arrk does not expose the Plex token in output.
- `nzbget list` reads the queue, history, status, settings or server volumes. Search filters queue/history names, `show download ID` displays a queue item, and `trigger pause|resume download` controls the queue. `delete download ID` removes a queue item after confirmation. Settings output redacts protected values.
- Seerr setup asks for its API key because its request, user, issue and settings commands require authentication. The key is available in Seerr's Settings → General page. Its status endpoint itself is public.
- `plex check` reads Plex server identity using its token.
- `nzbget check` calls its read-only JSON-RPC status and version methods using HTTP Basic authentication.
- `doctor` runs the applicable check for every configured service.

The APIs use a fifteen-second timeout and do not follow redirects.

## Code layout

- `main.go` is the entry point.
- `internal/app` maps commands to service checks and management operations.
- `internal/connection` contains service-specific API clients.
- `internal/doctor` builds the Sonarr report.
