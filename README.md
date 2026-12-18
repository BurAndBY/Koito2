<div align="center">

![Koito² logo](assets/logo-wide.svg)

_Koito² is my featureful fork of the Koito project, containing features that will probably not be pushed upstream._

</div>

Please support the developer of the original Koito here: [![Ko-Fi](https://img.shields.io/badge/Ko--fi-F16061?style=for-the-badge&logo=ko-fi&logoColor=white)](https://ko-fi.com/gabehf)

## Fork features

- 📋 Playlist support (custom covers, track ordering, JSPF export, public/private visibility)
- 👥 Multi-account support (per-account stats/scrobbles, customizable profile banners & avatars, read-only `/u/:username` profiles)
- 🔥 Obsessions (current & past track obsessions)
- 🎧 Last.fm 2.0 API support (`/2.0/` scrobbling, now playing, web token auth `/auth/lastfm`, read endpoints)
- 🔑 OpenID Connect (OIDC) SSO login & account linking
- 🛠️ UI & Windows fixes (404 page, Last Played row hover actions, themed calendar/time picker, graph tooltips)

## Demo

I don't currently host a public instance, but you can view the original project's demo at https://koito.mnrva.dev

## Screenshots

![screenshot one](assets/screenshot1_3.png)
![screenshot two](assets/screenshot2.png)
![screenshot three](assets/screenshot3.png)

## Installation

This fork is WIP and does not publish container images, so build the frontend and Go binary manually:

```sh
cd client
bun install
BUILD_TARGET=docker bun run build
cd ..
go build -o koito ./cmd/api
```

On Windows without CGO, build with `CGO_ENABLED=0 go build -o koito.exe ./cmd/api`.

## Importing Data

See the [data importing guide](https://koito.io/guides/importing/) in the docs.

Before importing, it is recommended you set up any image sources you want to have enabled. You can view the configuration options for image sources in the full list of configuration options.

## Full list of configuration options

See the [configuration reference](https://koito.io/reference/configuration/) in the docs.

### Fork-added config options

- `KOITO_OIDC_ISSUER`, `KOITO_OIDC_CLIENT_ID`, `KOITO_OIDC_CLIENT_SECRET`, `KOITO_OIDC_REDIRECT_URL`: OIDC provider settings (OIDC activates when issuer, client ID, and redirect URL are set; no default)
- `KOITO_OIDC_PROVIDER_NAME`: Display name on the SSO button (default `"SSO"`)
- `KOITO_OIDC_SCOPES`: Requested OIDC scopes (default `"openid profile email"`)
- `KOITO_OIDC_AUTO_REGISTER`: Auto-create Koito accounts on first SSO login (default `true`; set `"false"` to disable)
