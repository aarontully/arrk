# Prowlarr

Connect with `arrk prowlarr setup`, then check the connection and Prowlarr health with `arrk prowlarr check`.

## Read and search

| Command | Purpose |
| --- | --- |
| `arrk prowlarr list indexers` / `indexer-status` | Inspect configured indexers and their status. |
| `arrk prowlarr list applications` | Show connected Arr applications. |
| `arrk prowlarr list download-clients` | Show download clients. |
| `arrk prowlarr list tags` | Show tags. |
| `arrk prowlarr list history` / `events` | Show history. |
| `arrk prowlarr list logs` / `tasks` / `updates` / `settings` | Inspect diagnostics and host information. |
| `arrk prowlarr list indexer-schemas`, `application-schemas`, or `download-client-schemas` | Show configuration templates. |
| `arrk prowlarr show indexer ID` | Show an indexer. |
| `arrk prowlarr show application ID` | Show an application. |
| `arrk prowlarr show download-client ID` | Show a download client. |
| `arrk prowlarr search QUERY` | Search configured indexers. |

## Changes

| Command | Purpose |
| --- | --- |
| `arrk prowlarr configure indexer --json FILE` | Add an indexer from a JSON object. |
| `arrk prowlarr configure application --json FILE` | Add an application from a JSON object. |
| `arrk prowlarr configure download-client --json FILE` | Add a download client from a JSON object. |
| `arrk prowlarr update indexer ID --enabled=false` | Enable or disable an indexer. |
| `arrk prowlarr update application ID --enabled=false` | Enable or disable an application. |
| `arrk prowlarr update download-client ID --enabled=false` | Enable or disable a download client. |
| `arrk prowlarr update tag ID --label LABEL` | Rename a tag. |
| `arrk prowlarr update RESOURCE ID --json FILE` | Merge JSON fields into an existing resource. |
| `arrk prowlarr delete indexer ID`, `application ID`, `download-client ID`, or `tag ID` | Remove the selected entry after confirmation. |
| `arrk prowlarr trigger task TASK-NAME` | Run a scheduled task by its displayed name. |

API keys and provider credentials are redacted from command output.
