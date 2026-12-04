# Sonarr

Connect with `arrk sonarr setup`, then check the connection and Sonarr health with `arrk sonarr check`.

## Library and information

| Command | Purpose |
| --- | --- |
| `arrk sonarr list series` | List series. |
| `arrk sonarr list series --name NAME` | Match a full series title, case-insensitively. |
| `arrk sonarr list series --contains TEXT` | Match a title substring, case-insensitively. |
| `arrk sonarr list root-folders` | Show configured root folders and free space. |
| `arrk sonarr list queue` / `downloads` | Show queued downloads. |
| `arrk sonarr list indexers` / `download-clients` | Show configured providers. |
| `arrk sonarr list blocklist` | Show rejected releases. |
| `arrk sonarr list history` / `events` | Show history. |
| `arrk sonarr list logs` / `tasks` / `updates` / `settings` | Inspect service diagnostics and host information. |
| `arrk sonarr list indexer-schemas` / `download-client-schemas` | Show provider configuration templates. |
| `arrk sonarr show series ID` | Show a series with episodes and history. |
| `arrk sonarr show episode ID` | Show an episode. |
| `arrk sonarr search library QUERY` | Find a series in the library. |
| `arrk sonarr search releases episode ID` | Look up releases for an episode. |

## Changes

| Command | Purpose |
| --- | --- |
| `arrk sonarr add series --tvdb-id ID --root-folder PATH --quality-profile ID` | Add a series. `--language-profile ID`, `--monitored=false`, and `--search` are optional. |
| `arrk sonarr configure root-folder PATH` / `tag LABEL` | Add a root folder or tag. |
| `arrk sonarr configure indexer --json FILE` / `download-client --json FILE` | Add a provider from a JSON object. |
| `arrk sonarr update series ID --monitored=false` | Change series monitoring. |
| `arrk sonarr update indexer ID --enabled=false` / `download-client ID --enabled=false` | Enable or disable a provider. |
| `arrk sonarr update tag ID --label LABEL` | Rename a tag. |
| `arrk sonarr update RESOURCE ID --json FILE` | Merge JSON fields into an existing resource. |
| `arrk sonarr delete series ID` | Remove a series from Sonarr and keep its files. Add `--delete-files` to delete them too. |
| `arrk sonarr delete download ID` | Remove a queue item. Add `--remove-from-client` to remove it from the download client. |
| `arrk sonarr delete indexer ID`, `download-client ID`, `root-folder ID`, `tag ID`, or `blocklist ID` | Remove the selected entry. Confirmation is required. |
| `arrk sonarr trigger search series ID` | Search for missing episodes. |
| `arrk sonarr trigger refresh series ID` / `scan series ID` | Refresh series metadata or rescan its files. |
| `arrk sonarr trigger task TASK-NAME` | Run a scheduled task by its displayed name. |

Add `--yes` to supported delete commands to skip the confirmation prompt.
