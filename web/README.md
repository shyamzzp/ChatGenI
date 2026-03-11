# ChatGenI Web

Browser-based editor and live preview for the ChatGenI WhatsApp-style chat format.

## Run

```bash
npm install
npm run dev
```

## Build

```bash
npm run build
```

## Current scope

- Edit the existing ChatGenI JSON shape in the browser
- Import and export schema-compatible JSON files
- Adjust participants, message timing, wallpaper, overlay, audio metadata, and UI copy
- Preview the conversation in a WhatsApp-style phone frame
- Trigger MP4 generation through the local ChatGenI render bridge and download the result

## MP4 export

Run the Go bridge in another terminal:

```bash
go run ./cmd/chatgeni -listen :8080
```

Then start the web app:

```bash
npm install
npm run dev
```

Notes:

- The Vite dev server proxies `/api/*` to `http://127.0.0.1:8080` by default
- Override the proxy target with `VITE_RENDER_API_PROXY_TARGET`
- For deployed builds, set `VITE_RENDER_API_BASE_URL` if the render API is hosted on a different origin
