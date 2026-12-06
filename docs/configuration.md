# Configuration file

Arrk keeps all configured services in one JSON file named `config.json`. The file is created automatically when you run a service's setup command. To print its full path, run:

```sh
arrk config
```

You can also create or update the file by running setup for each service you use. Setup prompts for missing values and hides API keys, tokens, and passwords as you enter them:

```sh
arrk sonarr setup
arrk radarr setup
```

## Location

The file is saved in the `arrk` folder inside your operating system's user configuration directory:

| Operating system | Typical path |
| --- | --- |
| macOS | `~/Library/Application Support/arrk/config.json` |
| Windows | `%AppData%\arrk\config.json` |
| Linux | `$XDG_CONFIG_HOME/arrk/config.json`, or `~/.config/arrk/config.json` when `XDG_CONFIG_HOME` is not set |

Use `arrk config` to confirm the exact location on your computer.

## File format

The top-level object uses a service name for each configured service. Each service has a URL and the credentials that service requires. Here is an example with placeholder values for all currently supported services:

```json
{
  "sonarr": {
    "url": "http://192.168.1.20:8989",
    "api_key": "YOUR_SONARR_API_KEY"
  },
  "radarr": {
    "url": "http://192.168.1.20:7878",
    "api_key": "YOUR_RADARR_API_KEY"
  },
  "prowlarr": {
    "url": "http://192.168.1.20:9696",
    "api_key": "YOUR_PROWLARR_API_KEY"
  },
  "seerr": {
    "url": "http://192.168.1.20:5055",
    "api_key": "YOUR_SEERR_API_KEY"
  },
  "plex": {
    "url": "http://192.168.1.20:32400",
    "token": "YOUR_PLEX_TOKEN"
  },
  "nzbget": {
    "url": "http://192.168.1.20:6789",
    "username": "YOUR_NZBGET_USERNAME",
    "password": "YOUR_NZBGET_PASSWORD"
  }
}
```

Only include services you use. Replace the example addresses and placeholder credentials with values from your own services. Include `http://` or `https://` in each URL. NZBGet's password may be an empty string if authentication is disabled.

## Editing and keeping it safe

Run `arrk config` and open the path it prints in your preferred text editor. For example, on macOS or Linux:

```sh
nano "/path/printed/by/arrk/config.json"
```

Replace the example path with the actual path printed by arrk. Keep the JSON valid: use double quotes around names and values, and do not leave a comma after the last item in an object.

The file contains credentials. Do not commit it to a repository or share it publicly. Arrk creates the file with owner-only permissions. Setup is the recommended way to add credentials because secret values are hidden while you type; passing them as command-line flags can expose them in shell history or process listings.

After editing, check a service or run the complete diagnostic:

```sh
arrk sonarr check
arrk doctor
```
