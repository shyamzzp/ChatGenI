# ChatGenI

ChatGenI is a Go CLI that turns a chat JSON file into a WhatsApp-style portrait MP4. It renders the conversation frame by frame, supports profile photos, custom backgrounds, optional music, per-message timing controls, and exports an Instagram-ready video.

## Requirements

- Go 1.25+
- `ffmpeg` on your `PATH`

## Quick Start

Basic render:

```bash
go run ./cmd/chatgeni -input samples/weekend_chat.json -output output/weekend_chat.mp4
```

Web editor and live preview:

```bash
npm install
npm run dev
```

Web editor with MP4 render bridge:

```bash
go run ./cmd/chatgeni -listen :8080
cd web
npm install
npm run dev
```

Advanced render with background, avatars, and audio from JSON:

```bash
go run ./cmd/chatgeni -input samples/advanced_chat.json -output output/advanced_chat.mp4
```

Advanced render with CLI overrides:

```bash
go run ./cmd/chatgeni \
  -input samples/weekend_chat.json \
  -output output/custom.mp4 \
  -bg-image samples/assets/background.png \
  -audio samples/assets/bed.m4a \
  -audio-volume 0.25 \
  -audio-loop \
  -avatar ava=samples/assets/ava.png \
  -avatar noah=samples/assets/noah.png \
  -typing-ms 700 \
  -message-hold-ms 1500 \
  -subtitle "render preview" \
  -composer-placeholder "Type a message"
```

## CLI Flags

- `-input`: path to the chat JSON file
- `-listen`: start the HTTP render bridge instead of running a single export
- `-output`: output MP4 path
- `-workdir`: directory for intermediate PNG frames
- `-keep-frames`: keep rendered PNG frames after export
- `-width`: override output width
- `-height`: override output height
- `-fps`: override output FPS
- `-typing-ms`: override default typing duration
- `-message-hold-ms`: override default message hold duration
- `-ending-hold-ms`: override ending hold duration
- `-bg-image`: override background image path
- `-bg-color`: override background fallback color
- `-bg-overlay`: background image overlay opacity from `0` to `1`
- `-audio`: mux an audio file into the final MP4
- `-audio-volume`: audio volume multiplier from `0` to `2`
- `-audio-loop`: loop audio until the video ends
- `-mute`: disable audio even if JSON config includes it
- `-avatar`: repeatable participant avatar override in `id=path` format
- `-subtitle`: override the header subtitle
- `-composer-placeholder`: override the message composer placeholder

## JSON Format

Media paths inside JSON are resolved relative to the JSON file location.

```json
{
  "chat_title": "Launch Cut",
  "theme": "whatsapp",
  "background": {
    "image": "assets/background.png",
    "color": "#efe8df",
    "overlay_opacity": 0
  },
  "audio": {
    "path": "assets/bed.m4a",
    "volume": 0.25,
    "loop": true
  },
  "ui": {
    "header_subtitle": "render preview",
    "composer_placeholder": "Type a message"
  },
  "participants": [
    {
      "id": "ava",
      "display_name": "Ava",
      "side": "left",
      "avatar_color": "#7bc3a3",
      "avatar_image": "assets/ava.png"
    },
    {
      "id": "noah",
      "display_name": "Noah",
      "side": "right",
      "avatar_color": "#f4b183",
      "avatar_image": "assets/noah.png"
    }
  ],
  "messages": [
    {
      "sender": "ava",
      "text": "We need a cleaner cut for the launch reel.",
      "timestamp": "10:12 AM",
      "typing_ms": 650,
      "hold_ms": 1400,
      "pause_before_ms": 0,
      "pause_after_ms": 250,
      "show_typing": true
    },
    {
      "sender": "noah",
      "text": "I can export a portrait render with subtle pauses and music under it.",
      "timestamp": "10:13 AM",
      "show_typing": false,
      "hold_ms": 1800
    }
  ],
  "video": {
    "width": 1080,
    "height": 1920,
    "fps": 30,
    "typing_ms": 800,
    "message_hold_ms": 1400,
    "ending_hold_ms": 2200
  }
}
```

## Feature Notes

- `participants[].avatar_image`: per-user profile photo
- `background.image`: portrait background image, auto-scaled to cover the frame
- `audio.path`: optional music or voice bed added during MP4 export
- `messages[].typing_ms`: per-message typing duration override
- `messages[].hold_ms`: per-message on-screen hold duration override
- `messages[].pause_before_ms`: wait before typing starts
- `messages[].pause_after_ms`: wait after the message appears
- `messages[].show_typing`: disable typing animation for a specific message

## Output

- Portrait `1080x1920` MP4 by default
- WhatsApp-style header, bubbles, footer, and chat background
- Per-message timing controls for more realistic pacing
- H.264 video with `yuv420p` pixel format for broad mobile compatibility
- Optional AAC audio stream for Instagram-ready exports

## Web Render Bridge

- Start the bridge with `go run ./cmd/chatgeni -listen :8080`
- The web app posts the current JSON config to `POST /api/render` and downloads the returned MP4
- The bridge also exposes `GET /api/health` for availability checks
- In Vite dev, `/api/*` is proxied to `http://127.0.0.1:8080` by default
- Set `VITE_RENDER_API_PROXY_TARGET` if your local bridge runs on another origin during dev
- Set `VITE_RENDER_API_BASE_URL` for production builds where the API is not served from the same origin
