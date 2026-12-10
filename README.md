# Pulso

A self-hosted practice companion for guitarists who sing. It turns a structured training plan into a daily routine: a guided session timer, a metronome with automatic tempo progression, a weekly review ritual, song cards, and a reminder when you have not practiced today.

It is a single Go binary with the web app embedded. It runs on your own server, installs as a PWA on Android and Windows, and keeps all data in one file you control. One user per server.

[Português](README.pt-BR.md)

<p>
<img src="docs/img/today.png" width="24%" alt="Today screen">
<img src="docs/img/metronome.png" width="24%" alt="Metronome and 3-of-3 assistant">
<img src="docs/img/week.png" width="24%" alt="Plan week">
<img src="docs/img/review.png" width="24%" alt="Weekly review">
</p>

## What it does

- **Today.** Works out the week, day and cycle of the plan from your start date and shows the day's focus and session.
- **Guided session.** Block timers computed from the wall clock (a reload or a locked phone loses nothing), a cue every 3 to 5 minutes to switch exercise, short rests, screen wake lock, and a closing log with voice score and notes. A "short day" mode follows the plan's 45 minute rule.
- **Metronome.** Web Audio lookahead scheduler driven by a worker timer, so it stays steady in the background. Click on every beat, only on beat 1, or only on beats 2 and 4. Subdivisions, any meter, tap tempo.
- **3-of-3 assistant.** Starts an exercise at 70% of the target BPM, adds 5 BPM after 3 clean repetitions in a row, removes 10 after 2 errors in a row, and stores the best clean BPM per exercise.
- **Weekly review.** The 9-item checklist scored 1 to 5 (maximum 45), up to two priorities, show-simulation thresholds, and a chart of the evolution.
- **Songs, plan, library, history.** Your own song list (you add each song by hand: title, artist, duration, BPM with tap tempo, stage), the 12 weeks and the thematic cycles after them, the exercise catalog and fundamentals, a heat map of the last 26 weeks.
- **Reminders.** The server checks the clock in your time zone and, if no practice is logged that day, sends a Web Push notification at the times you configured. An optional webhook (for example an ntfy.sh topic) covers devices without browser push.
- **Offline.** The app shell is cached; changes made offline are queued and replayed when the connection returns.
- **Portuguese and English** UI.

The training content is not hard-coded. It lives in a *content pack* (JSON) that the app reads, so the same app can run other plans. See [docs/content-pack.md](docs/content-pack.md).

## Quick start

```sh
git clone <this repository> pulso && cd pulso
docker compose up -d --build
```

This listens on `127.0.0.1:8080`. Web Push and installing the PWA need HTTPS, so put a reverse proxy in front of it:

- Caddy (automatic certificates): [deploy/Caddyfile.example](deploy/Caddyfile.example)
- nginx: [deploy/nginx.conf.example](deploy/nginx.conf.example)

Open your domain, create the account (the first visitor creates it, so do this right away), then in **Settings** set the plan start date and enable notifications on each device you want reminders on. Use the **Send a test** button to check delivery.

Edit `PULSO_VAPID_SUBJECT` in `docker-compose.yml` to a contact address of yours. Push services use it to reach you if your server misbehaves.

Without Docker: `make build` (needs Go 1.24 and Node 22), then `PULSO_DATA=./data ./bin/pulso`.

## Configuration

| Variable | Flag | Default | Meaning |
|---|---|---|---|
| `PULSO_ADDR` | `-addr` | `:8080` | Listen address |
| `PULSO_DATA` | `-data` | `./data` | Directory holding `pulso.json` |
| `PULSO_PACK` | `-pack` | embedded | Path to a content pack JSON |
| `PULSO_VAPID_SUBJECT` | `-vapid-subject` | `mailto:pulso@example.com` | Contact sent to push services |
| `PULSO_TRUST_PROXY` | `-trust-proxy` | off (`1` to enable) | Trust `X-Forwarded-Proto` and `X-Forwarded-For`. Turn on only behind your own reverse proxy |

Commands: `pulso passwd` resets the password (reads it from stdin or `PULSO_NEW_PASSWORD`), `pulso healthcheck` exits 0 when the server answers, `pulso -version`.

Everything else (language, time zone, plan start, reminder times and days, webhook) is set inside the app.

## Your data

All state is one file, `pulso.json`, written atomically (temp file, fsync, rename) with mode 0600. The VAPID push keys live in it too: if you lose them, each device has to enable notifications again. Back up with **Settings, Export** (sessions, reviews, songs, settings) or by copying the file while the server runs.

## Security

- One account. The password is hashed with PBKDF2-HMAC-SHA256 (600,000 iterations). Sessions are random tokens stored only as SHA-256 hashes, in an HttpOnly, SameSite=Lax cookie (Secure behind HTTPS).
- Login is rate limited per address and globally.
- Every write needs a custom `X-Pulso` header, which a cross-site request cannot send without a CORS preflight the server never approves.
- Strict JSON decoding with size limits, validation of every field, and a Content Security Policy that only allows the app's own origin.
- The webhook URL is fetched by the server. It is set by the signed-in owner, but if you expose the server to other people, restrict outbound traffic.

## Development

```sh
make test       # go vet + go test -race, then typecheck + vitest
make dev-api    # terminal 1: API on :8080
make dev-web    # terminal 2: Vite dev server, proxies /api
make pack       # rebuild the content pack from tools/docpack/source.md
```

The Go server uses the standard library only (including the Web Push implementation: RFC 8291 encryption and VAPID signing, checked against the RFC's own test vector). The frontend is Vue 3, Pinia, vue-router, vue-i18n and Vite.

```
cmd/pulso          entry point and flags
internal/store     JSON file state, atomic writes
internal/auth      password hashing, sessions, rate limit
internal/api       HTTP handlers, validation, CSRF, headers
internal/push      Web Push (RFC 8291 + VAPID)
internal/scheduler reminder logic
internal/notify    push + webhook delivery
internal/pack      content pack validation
internal/webui     embedded app
web/               Vue app, service worker, PWA manifest
tools/docpack      converter from the plan document to the pack
```

## Status

Covered by tests: storage, auth, API validation and flows, reminder timing across time zones, push encryption and VAPID, the tempo progression, the session timer and the offline queue. The built app was driven end to end in headless Chromium (session, metronome, review, backup, language switch, offline and reconnect).

Not verified on real hardware yet: push delivery through Google's and Microsoft's push services, the Docker build, and installing on a real Android phone and Windows PC.

Not built yet: audio recording upload and waveform player, photos, per-exercise BPM charts, level tests, a SQLite store (the `Store` boundary is small on purpose). English translations of the pack content are partial; missing strings fall back to Portuguese.

## License

MIT, see [LICENSE](LICENSE). Created by Rafael Basso Sberse; see [AUTHORS.md](AUTHORS.md) for contributors.
