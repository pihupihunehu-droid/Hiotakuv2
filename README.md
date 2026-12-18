# Hiotakuv2 — MovieBox API (Go)

Clean Go rebuild of the Python `moviebox-internal-api` (FastAPI) server,
trimmed to the catalogue + search + playback surface. User library
(watchlist/history) is intentionally not part of this API — it lives in
the app's own database. Stdlib only, no third-party Go modules.

> Naming rule used everywhere in this folder: file and folder names contain
> no hyphens or dashes — only letters, digits and underscores (`snake_case`).

## Auth model

The upstream gateway requires a token on every request. The server
obtains one automatically per session via the official guest
visitor-login bootstrap (see `internal/session`); clients never need to
log in. No login/register endpoints are exposed.

If a hosting edge blocks visitor-login, the bundled fallback guest token
is used. Set `MOVIEBOX_GUEST_TOKEN` to inject a newer fallback token
without rebuilding; it may also be set in Render's environment.

## Run

```bash
go run ./cmd/server
# or build a binary:
go build -o hiotakuv2_server ./cmd/server && ./hiotakuv2_server
```

Listens on `0.0.0.0:8000` by default. Override with `PORT`, `HOST` or
`ADDR`. `CORS_ORIGINS` / `FRONTEND_URL` extend the CORS allow list.

Deploy in Oregon or Frankfurt. The upstream gateway returns
`403 Service not available in current region` from Render's Singapore
region; Render cannot change an existing service's region, so create a new
service in a supported region if needed.

## Structure

```
cmd/server/main.go            entry point only (config -> router -> listen)
internal/
  config/config.go            env configuration
  httputil/                   JSON responses, 422s, query/body parsing
  moviebox/                   signed upstream client
    client.go                 host pool, failover, path healing, headers
    sign.go                   x-tr-signature, client token/build, GSLB sign
    device.go                 randomised device profile, spoofed IP, UA
    auth_state.go             per-session guest token state (internal)
    auth_service.go           visitor-login bootstrap (guest token)
    content.go                search/detail/categories upstream
    stream_service.go         play-info, resources, trap recovery upstream
    user_service.go           upstream watchlist/history helpers (internal)
    gslb.go                   domain conversion mirror lookup
  mapper/                     upstream JSON -> API response shaping
    item.go                   MapItem (subject normalisation)
    sections.go               tab sections + item extraction
    actor_room.go             MapActor / MapRoom
  session/session.go          in-memory sessions (+ visitor bootstrap)
  servercore/                 shared Server deps, session cookie, helpers
  router/                     mux wiring + CORS middleware
  handlers/                   one folder per domain, one file per endpoint
    root/health.go            GET /  GET /health
    catalog/                  home, movies, anime, trending, rankings,
                              discovery, tab, short_tv, asian, western,
                              nollywood
    search/                   search, search_suggestions, subtitle_search
    detail/                   detail, episodes
    stream/                   stream, download, subtitles, subtitle_proxy
                              (+ fake_stream detection helper)
```

## Endpoints (22)

Catalogue: `/`, `/health`, `/home`, `/movies`, `/anime`, `/trending`,
`/rankings`, `/discovery`, `/short-tv`, `/asian`, `/western`, `/nollywood`,
`/tab/{id}`

Search: `/search`, `/search-suggestions`, `/subtitles/search`

Playback: `/detail/{id}`, `/episodes/{id}`, `/stream/{id}`,
`/download/{id}`, `/subtitles/{id}`, `/sub-proxy`

## Notes vs the Python version

- Removed by design: kids/education/music/game tabs, user library
  (history/watchlist — stored in the app's own DB), community rooms/posts,
  analytics, debug, launch-player (server-side mpv/vlc launcher), and the
  HTTP auth endpoints (guest bootstrap is internal and automatic).
- Session cookies are set whenever a new guest session is created.
- Stream cluster failover honours the forced cluster host (the Python
  rotation re-ran against the pool); all other resolver phases match.
- Upstream JSON numbers keep full precision (19-digit subject ids).
