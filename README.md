# ChatGenI

ChatGenI is a Go CLI that turns a chat JSON file into a WhatsApp-style portrait MP4. It renders the conversation frame by frame, animates a short typing state before each message, and exports an Instagram-ready video.

## Requirements

- Go 1.25+
- `ffmpeg` on your `PATH`

## Usage

```bash
go run ./cmd/chatgeni -input samples/weekend_chat.json -output output/weekend_chat.mp4
```

Optional flags:

- `-workdir`: keep frames in a specific directory
- `-keep-frames`: do not delete rendered PNG frames after the MP4 is created

## JSON Format

```json
{
  "chat_title": "Weekend Plans",
  "theme": "whatsapp",
  "participants": [
    { "id": "ava", "display_name": "Ava", "side": "left", "avatar_color": "#7bc3a3" },
    { "id": "noah", "display_name": "Noah", "side": "right", "avatar_color": "#c7efda" }
  ],
  "messages": [
    { "sender": "ava", "text": "Hey, are we still doing brunch tomorrow?", "timestamp": "9:41 AM" },
    { "sender": "noah", "text": "Yes. I found a place with a rooftop view.", "timestamp": "9:42 AM" }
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

## Output

- Portrait 1080x1920 MP4 by default
- WhatsApp-style header, bubbles, footer, and chat background
- Typing animation before each message lands
- H.264 video with `yuv420p` pixel format for broad mobile compatibility
