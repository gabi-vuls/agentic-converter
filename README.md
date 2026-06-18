# Revela — self-hosted image converter

A small, fast, login-less web app for batch-converting images between formats —
plus bundling images into a PDF, splitting a PDF back into images, and
compressing in place. Upload up to 100 files, pick what you want per file or in
bulk, convert, and download — individually or as a ZIP. Files are deleted as
soon as you download them, and anything left behind is swept away after an hour.

Built for self-hosting on modest hardware (an old laptop is plenty). Everything
runs in two small Docker containers.

> This is **v0.1**: a non-agentic converter for images and PDFs. (The repo's
> longer-term goal of "convert anything with an LLM" is future work.)

- **Backend:** Go + [libvips](https://www.libvips.org/) — fast and low-memory.
- **Frontend:** React + Vite + Tailwind, served by nginx (which also proxies the API).

## Features

- Convert between **HEIC, JPEG, PNG, WebP, AVIF, TIFF, GIF** (read *and* write,
  including HEIC/AVIF).
- **Images → PDF:** combine images into a single multi-page PDF, one image per
  page. Drag to reorder pages first.
- **PDF → images:** split a PDF into one image per page (choose format + DPI).
- **Compress** images in place (keep the format, drop the quality/size).
- Per-image **or** bulk target-format selection.
- **Quality** control for lossy formats.
- **Resize** to a maximum dimension (keeps aspect ratio, never upscales).
- **Strip EXIF/GPS** metadata for privacy.
- **Drag-to-reorder** and click-any-image **preview**.
- **ZIP** download for the whole batch.
- Light / dark theme (defaults to light, remembers your choice).
- No login, no database, no tracking. Files are ephemeral.

## Run it

You need [Docker](https://docs.docker.com/get-docker/) with Compose.

```bash
docker compose up -d --build
```

Then open **http://localhost:8080** (or `http://<machine-ip>:8080` from another
device). That's it — `restart: unless-stopped` keeps it running across reboots.

To update after pulling changes:

```bash
docker compose up -d --build
```

To stop:

```bash
docker compose down
```

### Using it over Tailscale

Because the app needs no login, the simplest safe setup is to **not** expose it
to the public internet and reach it over your tailnet instead:

1. Install Tailscale on the host laptop and run `tailscale up`.
2. From any other device on your tailnet, open `http://<host>:8080` using the
   host's Tailscale name or `100.x.y.z` IP.

(Optionally put it behind `tailscale serve` for HTTPS on your tailnet.)

## Configuration

Set these as environment variables on the **backend** service in
`docker-compose.yml`:

| Variable           | Default | Meaning                                            |
| ------------------ | ------- | -------------------------------------------------- |
| `MAX_FILES`        | `100`   | Max images accepted per upload.                    |
| `MAX_FILE_SIZE_MB` | `50`    | Max size of a single uploaded file.                |
| `FILE_TTL`         | `1h`    | Leftover files older than this are auto-deleted.   |
| `SWEEP_INTERVAL`   | `5m`    | How often the cleanup sweeper runs.                |
| `MAX_WORKERS`      | #CPUs   | Parallel conversion workers (bounds memory).       |
| `PORT`             | `8080`  | Backend listen port (inside the container).        |
| `DATA_DIR`         | `/data` | Where uploads/outputs live (a Docker volume).      |

> If you raise `MAX_FILE_SIZE_MB` a lot, also bump `client_max_body_size` in
> `frontend/nginx.conf`.

## How files are handled

1. You upload images → stored in a per-batch temp directory.
2. You convert → originals are deleted, outputs are written.
3. You download a file → that output is deleted immediately. Downloading the ZIP
   deletes the whole batch.
4. Anything never downloaded is removed by the sweeper after `FILE_TTL`.

Nothing is persisted between restarts beyond what's briefly on the data volume,
and the sweeper also clears orphaned directories on startup.

## Notes & limitations (v0.1)

- Animated GIFs and multi-page TIFFs are converted as a single (first) frame.
- EXIF orientation is baked into the pixels, so rotated phone photos stay upright
  even after metadata is stripped.
- **Images → PDF:** each page is sized to its image (no margins); pages follow
  the on-screen order (drag to rearrange).
- **PDF → images:** pages are rasterised at the chosen DPI (default 150). To
  convert PDFs, upload only PDFs (don't mix them with images in one batch).
- This is a personal-use tool with no authentication — keep it on your LAN or
  tailnet.

## Development

Run the two pieces directly without Docker:

```bash
# backend (needs libvips installed locally: `brew install vips` / `apt install libvips-dev`)
cd backend && DATA_DIR=./data go run .

# frontend (proxies /api to http://localhost:8080)
cd frontend && npm install && npm run dev
```

The Vite dev server runs on http://localhost:5173.
