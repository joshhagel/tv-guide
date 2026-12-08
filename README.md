# tv-guide

Spokane HDHomeRun XMLTV guide provider in Go. Discovers channels from your HDHomeRun, pulls SiliconDust XMLTV guide data, enriches with a Spokane station overlay, and serves Jellyfin-compatible XMLTV. Video still comes from Jellyfin’s HDHomeRun tuner — this service is guide-only.

On startup it loads a cached guide if present, runs one blocking SiliconDust refresh, then listens and continues refreshing in the background with random jitter between `REFRESH_MIN_HOURS` and `REFRESH_MAX_HOURS` (SiliconDust requires non-fixed scheduling). Each refresh reads fresh `DeviceAuth` from the tuner, downloads gzip XMLTV from SiliconDust, optionally filters to favorites, applies Spokane overlays, and writes the cache atomically. `/xmltv.xml` is served as plain XML (not `Content-Encoding: gzip`) for Jellyfin compatibility. Failed refreshes keep serving stale data and retry sooner when the cache is empty; `/status` reports last success and errors.

## HTTP endpoints

| Path | Description |
|------|-------------|
| `GET /xmltv.xml` | XMLTV document for Jellyfin |
| `GET /health` | Liveness (`ok`) |
| `GET /status` | JSON refresh/cache status |
| `GET /channels` | JSON lineup with `xmltvChannelId` |

## Environment

| Variable | Default |
|----------|---------|
| `HDHR_BASE_URL` | `http://10.0.30.99` |
| `PORT` | `8080` |
| `REFRESH_MIN_HOURS` | `20` |
| `REFRESH_MAX_HOURS` | `28` |
| `FAVORITES_ONLY` | `false` |
| `CACHE_PATH` | `cache/xmltv.xml` (Compose uses `/data/cache/xmltv.xml`) |
| `HDHR_ACCOUNT_EMAIL` | _(empty)_ — optional SiliconDust account email; uses Email+DeviceIDs with the tuner’s DeviceID |

### SiliconDust HTTP 403 / refresh failures

`api.hdhomerun.com` rate-limits frequent XMLTV downloads. This service:

- Refreshes only from a **background loop** (not on each Jellyfin `/xmltv.xml` poll), after one blocking startup refresh
- Coalesces concurrent refreshes (single-flight)
- Retries in **1–3 minutes** while the cache is empty, and **15–30 minutes** after any failed refresh that still has stale data (including HTTP 403), instead of waiting a full day

If you still see 403 after deploy: wait a few minutes, ensure a single `tv-guide` replica, and confirm the HDHomeRun can reach SiliconDust (guide sync). Optional: set `HDHR_ACCOUNT_EMAIL` to your my.hdhomerun.com account email.

## Local development (asdf)

Go is pinned in [`.tool-versions`](.tool-versions) to **1.27.3**:

```bash
asdf install          # installs golang 1.27.3
asdf reshim golang
go test ./...
go build -o bin/tv-guide ./cmd/tv-guide
./bin/tv-guide
```

## Docker / Komodo

```bash
docker compose up --build
```

[`compose.yaml`](compose.yaml) exposes port `8080` and persists the guide cache under `/data/cache`. For Komodo, create a Stack pointing at this repo’s `compose.yaml` (or host copy), set `HDHR_BASE_URL` if needed, and deploy on a server that can reach the HDHomeRun.

**Network:** the container must reach `10.0.30.99`. If Docker bridge cannot, use `network_mode: host`, macvlan, or a route into that subnet.

## Jellyfin setup

1. Keep the existing **HDHomeRun** tuner (`http://10.0.30.99`).
2. Dashboard → Live TV → Guide Data Providers → add **XMLTV**.
3. XMLTV URL (plain XML — do not use a `.gz` suffix unless you change the path):
   - Same Compose network: `http://tv-guide:8080/xmltv.xml`
   - Host port: `http://<komodo-host>:8080/xmltv.xml`
4. Confirm `GET /status` shows non-zero `bytes` before refreshing the guide.
5. Refresh Guide Data → **Map Channels** (match by GuideNumber / display name).
6. Do not enable Schedules Direct at the same time — Jellyfin allows only one guide provider type.

If Jellyfin logs `Skipping the XMLTV download after a recent failure`, it is in a ~1 hour backoff after a prior failed download (often HTTP 503 while the guide was empty). Wait until `/status` is healthy, then re-save the XMLTV provider (or restart Jellyfin) to clear the backoff and refresh again.

## Fixtures

`fixtures/discover.json` and `fixtures/lineup.json` were captured from the live HDHomeRun at `10.0.30.99` (`DeviceAuth` redacted). `fixtures/xmltv-sample.xml` is a synthetic SiliconDust-shaped snippet for tests. See [`fixtures/README.md`](fixtures/README.md).
