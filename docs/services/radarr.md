# Radarr

Radarr and Sonarr already share the same main command families. Radarr's resources use movie and collection names, while Sonarr works with series and episodes. Connect with `arrk radarr setup`, then check the connection and Radarr health with `arrk radarr check`.

## Library and information

| Command | Purpose |
| --- | --- |
| `arrk radarr list movies` | List movies. |
| `arrk radarr list movies --name NAME` | Match a full movie title, case-insensitively. |
| `arrk radarr list movies --contains TEXT` | Match a title substring, case-insensitively. |
| `arrk radarr list collections` | Show collections and their movie counts. |
| `arrk radarr list root-folders` | Show configured root folders. |
| `arrk radarr list queue` / `downloads` | Show queued downloads. |
| `arrk radarr list indexers` / `download-clients` | Show configured providers. |
| `arrk radarr list blocklist` / `tags` | Show rejected releases or configured tags. |
| `arrk radarr list history` / `events` | Show history. |
| `arrk radarr list logs` / `tasks` / `updates` / `settings` | Inspect service diagnostics and host information. |
| `arrk radarr list indexer-schemas` / `download-client-schemas` | Show provider configuration templates. |
| `arrk radarr show movie ID` | Show a movie with history and file details. |
| `arrk radarr show collection ID` | Show a collection. |
| `arrk radarr search library QUERY` | Find a movie in the library. |
| `arrk radarr search collections QUERY` | Find a collection. |
| `arrk radarr search releases movie ID` | Look up releases for a movie. |

## Changes

| Command | Purpose |
| --- | --- |
| `arrk radarr add movie --tmdb-id ID --root-folder PATH --quality-profile ID` | Add a movie. `--monitored=false` and `--search` are optional. |
| `arrk radarr configure root-folder PATH` / `tag LABEL` | Add a root folder or tag. |
| `arrk radarr configure indexer --json FILE` / `download-client --json FILE` | Add a provider from a JSON object. |
| `arrk radarr update movie ID --monitored=false` / `collection ID --monitored=false` | Change monitoring. |
| `arrk radarr update indexer ID --enabled=false` / `download-client ID --enabled=false` | Enable or disable a provider. |
| `arrk radarr update tag ID --label LABEL` | Rename a tag. |
| `arrk radarr update RESOURCE ID --json FILE` | Merge JSON fields into an existing resource. |
| `arrk radarr delete movie ID` | Remove a movie from Radarr and keep its files. Add `--delete-files` to delete them too. |
| `arrk radarr delete download ID` | Remove a queue item. Add `--remove-from-client` to remove it from the download client. |
| `arrk radarr delete indexer ID`, `download-client ID`, `root-folder ID`, `tag ID`, or `blocklist ID` | Remove the selected entry. Confirmation is required. |
| `arrk radarr trigger search movie ID` | Search for a movie. |
| `arrk radarr trigger refresh movie ID` / `scan movie ID` | Refresh movie metadata or rescan its files. |
| `arrk radarr trigger task TASK-NAME` | Run a scheduled task by its displayed name. |

Add `--yes` to supported delete commands to skip the confirmation prompt.
