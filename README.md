# VergeCloud CLI

`vergecloud` manages VergeCloud products from the command line.

```sh
vergecloud login
vergecloud cdn domains list
vergecloud cdn --help
```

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

`internal/sources/<product>/` is generated from the product's OpenAPI spec by
[platform-blueprints](https://github.com/vergecloud/platform-blueprints); do not edit it. To add a
product, add its `Command(auth.Authorize)` to `main.go`.

Branch from `dev` and open pull requests against `dev`, using
[conventional commits](https://www.conventionalcommits.org).
