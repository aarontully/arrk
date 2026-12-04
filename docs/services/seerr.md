# Seerr

Connect with `arrk seerr setup`, then check the service with `arrk seerr check`. Seerr setup asks for an API key because the management commands require authentication.

## Read and search

| Command | Purpose |
| --- | --- |
| `arrk seerr list requests` | List requests. |
| `arrk seerr list users` | List users. |
| `arrk seerr list issues` | List issues. |
| `arrk seerr list settings` | Read main settings. |
| `arrk seerr show request ID` | Show a request. |
| `arrk seerr show movie ID` / `show series ID` | Show discovered media details. |
| `arrk seerr search QUERY` | Search for movies and shows. |

## Requests

| Command | Purpose |
| --- | --- |
| `arrk seerr add request movie --media-id TMDB_ID` | Request a movie. |
| `arrk seerr add request tv --media-id TMDB_ID` | Request a show. Optional flags: `--tvdb-id ID`, `--seasons 1,2`, and `--4k`. |
| `arrk seerr update request ID --status=approve` | Approve a request. |
| `arrk seerr update request ID --status=decline` | Decline a request. |

User tokens and credentials are redacted from command output.
