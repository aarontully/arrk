# Seerr

Connect with `arrk seerr setup`, then check the service with `arrk seerr check`. Seerr setup asks for an API key because the management commands require authentication.

## Read and search

| Command | Purpose |
| --- | --- |
| `arrk seerr list requests` | List requests as Seerr JSON. |
| `arrk seerr list requests --compact` | Show a concise table with title, request and media status, requester, and date. |
| `arrk seerr list requests --titles-only` | Print one media title per matching request. |
| `arrk seerr list requests --filter unavailable` | Show requests that are pending or approved and whose media is not available yet. |
| `arrk seerr list requests --filter not-completed` | Show every request except completed requests, including declined and failed requests. |
| `arrk seerr list requests --filter pending` | Show requests waiting for approval. |
| `arrk seerr list requests --type movie` | Show only movie requests; use `tv` for series. |
| `arrk seerr list requests --user "alex"` | Match requester display name or username. |
| `arrk seerr list requests --contains "dune"` | Match part of a movie or series title. Use `--title "Dune"` for an exact title. |
| `arrk seerr list requests --from 2026-01-01 --to 2026-01-31` | Filter by request creation date, inclusive. |
| `arrk seerr list users` | List users. |
| `arrk seerr list issues` | List issues. |
| `arrk seerr list settings` | Read main settings. |
| `arrk seerr show request ID` | Show a request. |
| `arrk seerr show movie ID` / `show series ID` | Show discovered media details. |
| `arrk seerr search QUERY` | Show matching movies and TV in a table with title, type, TMDB ID, year, and media status. |
| `arrk seerr search QUERY --json` | Show the full Seerr search response. |

## Requests

| Command | Purpose |
| --- | --- |
| `arrk seerr add request movie --media-id TMDB_ID` | Request a movie. |
| `arrk seerr add request tv --media-id TMDB_ID --seasons 1,2` | Request selected show seasons. Optional flags: `--tvdb-id ID` and `--4k`. |
| `arrk seerr update request ID --status=approve` | Approve a request. |
| `arrk seerr update request ID --status=decline` | Decline a request. |

User tokens and credentials are redacted from command output.

The `--filter` options are `all`, `pending`, `approved`, `unavailable`, `available`, `processing`, `failed`, `completed`, `deleted`, and `not-completed`. `not-completed` includes all request statuses except completed. Filters can be combined with `--type`, `--user`, title filters, and date bounds. Title output and title matching resolve titles through Seerr's movie or TV detail endpoints; this adds one detail lookup per distinct media item in the result set.
