# NZBGet

Connect with `arrk nzbget setup`, then check NZBGet's status and version with `arrk nzbget check`.

## Commands

| Command | Purpose |
| --- | --- |
| `arrk nzbget` | Show the active queue with per-download and overall progress. |
| `arrk nzbget list queue` | Show the same progress view. |
| `arrk nzbget watch` | Keep the queue display live, refreshing every two seconds. Press Ctrl+C to exit. |
| `arrk nzbget list history` | List completed and removed downloads. |
| `arrk nzbget list status` | Show server status. |
| `arrk nzbget list settings` | Show settings with protected values redacted. |
| `arrk nzbget list volumes` | Show server volumes. |
| `arrk nzbget show download ID` | Show a queued download. |
| `arrk nzbget search queue QUERY` / `search history QUERY` | Filter downloads by name. |
| `arrk nzbget trigger pause download` | Pause downloads. |
| `arrk nzbget trigger resume download` | Resume downloads. |
| `arrk nzbget delete download ID` | Remove a queued download after confirmation. Add `--yes` to skip the prompt. |

NZBGet uses HTTP Basic authentication. Its password is hidden when entered at setup.
