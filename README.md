# VergeCloud CLI

[![CI](https://github.com/vergecloud/vergecloud-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/vergecloud/vergecloud-cli/actions/workflows/ci.yml)
[![Release](https://github.com/vergecloud/vergecloud-cli/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/vergecloud/vergecloud-cli/actions/workflows/release.yml)
[![Platforms](https://img.shields.io/badge/platforms-linux%20%7C%20macOS%20%7C%20windows%20%7C%20freebsd-042A2B)](https://github.com/vergecloud/vergecloud-cli/releases)

`vergecloud` manages VergeCloud products from the command line.

## Install

### Latest version

Linux, macOS, FreeBSD and Git Bash on Windows:

```sh
bash <(curl -fsSL https://github.com/vergecloud/vergecloud-cli/releases/latest/download/install.sh)
```

Windows PowerShell:

```powershell
irm https://github.com/vergecloud/vergecloud-cli/releases/latest/download/install.ps1 | iex
```

### Specific version

Replace `v1.0.0-beta.0` with any version from the [releases page](https://github.com/vergecloud/vergecloud-cli/releases).

Linux, macOS, FreeBSD and Git Bash on Windows:

```sh
bash <(curl -fsSL https://github.com/vergecloud/vergecloud-cli/releases/download/v1.0.0-beta.0/install.sh)
```

Windows PowerShell:

```powershell
irm https://github.com/vergecloud/vergecloud-cli/releases/download/v1.0.0-beta.0/install.ps1 | iex
```

The script detects your system and processor, checks the download's SHA-256 checksum and installs
without `sudo`. Run it again to update.

Archives and `.deb`, `.rpm` and `.apk` packages are on the
[releases page](https://github.com/vergecloud/vergecloud-cli/releases).

## Usage

```sh
vergecloud login
vergecloud                      # open the dashboard
vergecloud cdn domains list
vergecloud cdn checkup example.com
vergecloud cdn --help
```

## Tab completion

Press Tab to complete commands and flags. The install script sets this up for bash, zsh and fish,
and the packages include it. Bash also needs the `bash-completion` package. For other setups see
`vergecloud completion --help`; in PowerShell, add this line to your `$PROFILE`:

```powershell
vergecloud completion powershell | Out-String | Invoke-Expression
```

## Dashboard

Run `vergecloud` alone in a terminal to browse your domains: traffic, DNS, SSL/TLS, security,
caching and a checkup. The keys are listed at the bottom of the screen.

The Checkup tab explains each problem. Where one request fixes it, press `f`, also for the items
of the Smart Checker report: the dashboard shows the exact command, asks for confirmation, applies
it and checks again. Nothing else in the dashboard changes your settings.

## Checkup

`vergecloud cdn checkup <domain>` checks DNS, the website, its certificate, the origin and the
settings of a domain, and suggests a fix for each problem. The command changes nothing. Add `--verbose` for
every DNS record and host. The exit code is 1 when a check fails, so it also works in CI.

`vergecloud cdn checkup --all` checks every active domain, four at a time, and lists the worst first.
Domains that are not active are only counted; `--verbose` lists them. When the API limits the rate,
the command waits and tries again.

## Compare domains

`vergecloud cdn diff <domain> <other-domain>` lists the SSL, WAF, firewall and caching settings that
differ. It changes nothing. The exit code is 1 when the settings differ. In a terminal, a WAF package
that only one domain has takes one row, and lists show what the other domain lacks. Pipes and `-o json`
get every value under its API name.

## Back up and restore

```sh
vergecloud cdn export example.com > example.com.json
vergecloud cdn restore example.com.json
```

`export` saves the SSL, WAF, firewall and caching settings and all DNS records. Certificates, rules,
page rules and load balancers are not in the file.

`restore` shows what differs from the file, asks for confirmation and changes only that. It never
deletes: records and WAF packages that are not in the file stay, and are listed. If some changes fail,
the others still apply, and the exit code is 1. Scripts need `--yes`; without it they only get the list.

## Output

Results are tables with the most useful fields. Use `-o json` for every field and in scripts:

```sh
vergecloud cdn domains list -o json | jq -r '.data[].domain'
```

Set `NO_COLOR=1` to turn colours off.

Deletes ask for confirmation in a terminal; add `--yes` to skip it. Scripts are not asked.

## Authentication

| Method | Use | How |
| --- | --- | --- |
| OAuth2 | People | `vergecloud login`, `vergecloud logout` |
| API key | CI and scripts | `VERGECLOUD_API_KEY` |

The API key wins when both are present. Login needs a browser on the same machine and one free
local port out of 8976, 8977 and 8978. The session is stored, readable only by you, in
`vergecloud/session.json` under your user config directory, and is only sent to the endpoint you
logged in to.

| Variable | Default |
| --- | --- |
| `VERGECLOUD_ENDPOINT` | `https://api.vergecloud.com` |
| `VERGECLOUD_AUTH_URL` | `https://auth.vergecloud.com` |
| `VERGECLOUD_CLIENT_ID` | Set in release builds |

## Development

`internal/sources/<product>/` is generated from the product's OpenAPI spec by an internal
generator; do not edit it. To add a product, add its `Command(auth.Authorize)` to `main.go`.

Branch from `dev` and open pull requests against `dev`, using
[conventional commits](https://www.conventionalcommits.org).

## License

[Apache-2.0](LICENSE)
