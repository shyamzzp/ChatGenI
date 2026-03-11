import { useEffect, useRef, useState, type ChangeEvent } from 'react'
import './App.css'

type Side = 'left' | 'right'
type RenderBridgeStatus = 'checking' | 'ready' | 'unavailable'

type Participant = {
  id: string
  display_name: string
  side: Side
  avatar_color: string
  avatar_image: string
}

type Message = {
  sender: string
  text: string
  timestamp: string
  typing_ms: number
  hold_ms: number
  pause_before_ms: number
  pause_after_ms: number
  show_typing: boolean
}

type ChatConfig = {
  chat_title: string
  theme: 'whatsapp'
  participants: Participant[]
  messages: Message[]
  video: {
    width: number
    height: number
    fps: number
    typing_ms: number
    message_hold_ms: number
    ending_hold_ms: number
  }
  background: {
    color: string
    image: string
    overlay_opacity: number
  }
  audio: {
    path: string
    volume: number
    loop: boolean
  }
  ui: {
    header_subtitle: string
    composer_placeholder: string
  }
}

const createParticipant = (index: number, side: Side): Participant => ({
  id: `person-${index + 1}`,
  display_name: side === 'left' ? 'Ava' : 'Noah',
  side,
  avatar_color: side === 'left' ? '#7bc3a3' : '#f4b183',
  avatar_image: '',
})

const createMessage = (sender: string, text = ''): Message => ({
  sender,
  text,
  timestamp: '10:12 AM',
  typing_ms: 900,
  hold_ms: 1600,
  pause_before_ms: 0,
  pause_after_ms: 180,
  show_typing: true,
})

const defaultConfig: ChatConfig = {
  chat_title: 'Weekend Plan',
  theme: 'whatsapp',
  background: {
    color: '#efe8df',
    image: '/whatsapp-wallpaper.png',
    overlay_opacity: 0,
  },
  audio: {
    path: '',
    volume: 0.85,
    loop: true,
  },
  ui: {
    header_subtitle: 'online',
    composer_placeholder: 'Message',
  },
  participants: [
    {
      id: 'ava',
      display_name: 'Ava',
      side: 'left',
      avatar_color: '#7bc3a3',
      avatar_image: '',
    },
    {
      id: 'noah',
      display_name: 'Noah',
      side: 'right',
      avatar_color: '#f4b183',
      avatar_image: '',
    },
  ],
  messages: [
    {
      sender: 'ava',
      text: 'Use the controls on the left to rewrite this whole conversation.',
      timestamp: '10:12 AM',
      typing_ms: 750,
      hold_ms: 1500,
      pause_before_ms: 0,
      pause_after_ms: 220,
      show_typing: true,
    },
    {
      sender: 'noah',
      text: 'Background, timing, participants, avatars, and export settings are all editable here.',
      timestamp: '10:13 AM',
      typing_ms: 950,
      hold_ms: 1800,
      pause_before_ms: 150,
      pause_after_ms: 180,
      show_typing: true,
    },
    {
      sender: 'ava',
      text: 'Import a JSON spec, tweak it in the browser, then export the updated config again.',
      timestamp: '10:14 AM',
      typing_ms: 1050,
      hold_ms: 1900,
      pause_before_ms: 100,
      pause_after_ms: 0,
      show_typing: false,
    },
  ],
  video: {
    width: 1080,
    height: 1920,
    fps: 30,
    typing_ms: 900,
    message_hold_ms: 1600,
    ending_hold_ms: 2200,
  },
}

const renderAPIBaseURL = import.meta.env.VITE_RENDER_API_BASE_URL?.trim() || ''

function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, value))
}

function readFileAsDataUrl(file: File) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error ?? new Error('Unable to read file'))
    reader.readAsDataURL(file)
  })
}

function safeNumber(value: unknown, fallback: number) {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

function getRenderURL(path: string) {
  if (!renderAPIBaseURL) {
    return path
  }
  return new URL(path, renderAPIBaseURL).toString()
}

function readBlobAsDataURL(blob: Blob) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error ?? new Error('Unable to read asset'))
    reader.readAsDataURL(blob)
  })
}

async function inlineHostedAsset(value: string) {
  const trimmed = value.trim()
  if (!trimmed || trimmed.startsWith('data:')) {
    return trimmed
  }
  if (!trimmed.startsWith('/') && !trimmed.startsWith(window.location.origin)) {
    return trimmed
  }

  const response = await fetch(trimmed)
  if (!response.ok) {
    throw new Error(`Unable to load asset ${trimmed}`)
  }

  return readBlobAsDataURL(await response.blob())
}

async function buildRenderPayload(config: ChatConfig): Promise<ChatConfig> {
  const [backgroundImage, participants] = await Promise.all([
    inlineHostedAsset(config.background.image),
    Promise.all(
      config.participants.map(async (participant) => ({
        ...participant,
        avatar_image: await inlineHostedAsset(participant.avatar_image),
      })),
    ),
  ])

  return {
    ...config,
    background: {
      ...config.background,
      image: backgroundImage,
    },
    participants,
  }
}

async function readRenderError(response: Response) {
  const text = (await response.text()).trim()
  if (!text) {
    return `Render failed with status ${response.status}`
  }

  try {
    const payload = JSON.parse(text) as { error?: string }
    if (typeof payload.error === 'string' && payload.error.trim()) {
      return payload.error
    }
  } catch {
    return text
  }

  return text
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}

function sanitizeFilename(value: string) {
  const cleaned = value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')

  return cleaned || 'chatgeni-export'
}

function getDownloadFilename(contentDisposition: string | null, fallback: string) {
  if (!contentDisposition) {
    return fallback
  }

  const quotedMatch = contentDisposition.match(/filename="([^"]+)"/i)
  if (quotedMatch?.[1]) {
    return quotedMatch[1]
  }

  const plainMatch = contentDisposition.match(/filename=([^;]+)/i)
  if (plainMatch?.[1]) {
    return plainMatch[1].trim()
  }

  return fallback
}

function normalizeConfig(input: Partial<ChatConfig>): ChatConfig {
  const participants =
    input.participants?.length !== 0
      ? input.participants?.map((participant, index) => ({
          id: participant.id?.trim() || `person-${index + 1}`,
          display_name: participant.display_name?.trim() || participant.id?.trim() || `Person ${index + 1}`,
          side: (participant.side === 'left' ? 'left' : 'right') as Side,
          avatar_color: participant.avatar_color || (index === 0 ? '#7bc3a3' : '#f4b183'),
          avatar_image: participant.avatar_image || '',
        })) ?? [createParticipant(0, 'left'), createParticipant(1, 'right')]
      : [createParticipant(0, 'left'), createParticipant(1, 'right')]

  const fallbackSender = participants[0]?.id ?? 'person-1'
  const messages =
    input.messages?.length !== 0
      ? input.messages?.map((message) => ({
          sender: message.sender || fallbackSender,
          text: message.text || '',
          timestamp: message.timestamp || '10:12 AM',
          typing_ms: safeNumber(message.typing_ms, 900),
          hold_ms: safeNumber(message.hold_ms, 1600),
          pause_before_ms: safeNumber(message.pause_before_ms, 0),
          pause_after_ms: safeNumber(message.pause_after_ms, 0),
          show_typing: message.show_typing ?? true,
        })) ?? [createMessage(fallbackSender)]
      : [createMessage(fallbackSender)]

  return {
    chat_title: input.chat_title || 'WhatsApp Chat',
    theme: 'whatsapp',
    participants,
    messages,
    video: {
      width: safeNumber(input.video?.width, 1080),
      height: safeNumber(input.video?.height, 1920),
      fps: safeNumber(input.video?.fps, 30),
      typing_ms: safeNumber(input.video?.typing_ms, 900),
      message_hold_ms: safeNumber(input.video?.message_hold_ms, 1600),
      ending_hold_ms: safeNumber(input.video?.ending_hold_ms, 2200),
    },
    background: {
      color: input.background?.color || '#efe8df',
      image: input.background?.image || '',
      overlay_opacity: clamp(safeNumber(input.background?.overlay_opacity, 0.18), 0, 1),
    },
    audio: {
      path: input.audio?.path || '',
      volume: clamp(safeNumber(input.audio?.volume, 0.85), 0, 2),
      loop: input.audio?.loop ?? false,
    },
    ui: {
      header_subtitle: input.ui?.header_subtitle || 'online',
      composer_placeholder: input.ui?.composer_placeholder || 'Message',
    },
  }
}

function formatDuration(ms: number) {
  const totalSeconds = Math.round(ms / 100) / 10
  return `${totalSeconds.toFixed(1)}s`
}

function initials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

function App() {
  const [config, setConfig] = useState<ChatConfig>(defaultConfig)
  const [visibleMessages, setVisibleMessages] = useState(defaultConfig.messages.length)
  const [typingPreviewIndex, setTypingPreviewIndex] = useState(-1)
  const [status, setStatus] = useState('Ready')
  const [renderBridgeStatus, setRenderBridgeStatus] = useState<RenderBridgeStatus>('checking')
  const [isRendering, setIsRendering] = useState(false)
  const importInputRef = useRef<HTMLInputElement | null>(null)

  useEffect(() => {
    setVisibleMessages((current) => clamp(current, 0, config.messages.length))
    setTypingPreviewIndex((current) => clamp(current, -1, config.messages.length - 1))
  }, [config.messages.length])

  useEffect(() => {
    let cancelled = false

    const probeBridge = async () => {
      try {
        const response = await fetch(getRenderURL('/api/health'))
        if (!cancelled) {
          setRenderBridgeStatus(response.ok ? 'ready' : 'unavailable')
        }
      } catch {
        if (!cancelled) {
          setRenderBridgeStatus('unavailable')
        }
      }
    }

    void probeBridge()

    return () => {
      cancelled = true
    }
  }, [])

  const participantsById = Object.fromEntries(config.participants.map((participant) => [participant.id, participant]))
  const leftParticipant =
    config.participants.find((participant) => participant.side === 'left') ?? config.participants[0]
  const rightParticipant =
    config.participants.find((participant) => participant.side === 'right') ?? config.participants[1] ?? leftParticipant

  const totalDurationMS =
    config.messages.reduce((sum, message) => {
      const typingMS = message.show_typing ? message.typing_ms || config.video.typing_ms : 0
      const holdMS = message.hold_ms || config.video.message_hold_ms
      return sum + message.pause_before_ms + typingMS + holdMS + message.pause_after_ms
    }, 0) + config.video.ending_hold_ms

  const previewMessages = config.messages.slice(0, visibleMessages)
  const typingMessage =
    typingPreviewIndex >= 0 && typingPreviewIndex < config.messages.length ? config.messages[typingPreviewIndex] : null
  const typingParticipant = typingMessage ? participantsById[typingMessage.sender] : null
  const isRenderBridgeReady = renderBridgeStatus === 'ready'

  const updateConfig = (updater: (current: ChatConfig) => ChatConfig) => {
    setConfig((current) => normalizeConfig(updater(current)))
  }

  const updateParticipant = <K extends keyof Participant>(index: number, key: K, value: Participant[K]) => {
    updateConfig((current) => {
      const previousParticipant = current.participants[index]
      const nextParticipants = current.participants.map((participant, participantIndex) =>
        participantIndex === index ? { ...participant, [key]: value } : participant,
      )

      if (key !== 'id' || !previousParticipant) {
        return { ...current, participants: nextParticipants }
      }

      return {
        ...current,
        participants: nextParticipants,
        messages: current.messages.map((message) =>
          message.sender === previousParticipant.id ? { ...message, sender: String(value) } : message,
        ),
      }
    })
  }

  const updateMessage = <K extends keyof Message>(index: number, key: K, value: Message[K]) => {
    updateConfig((current) => ({
      ...current,
      messages: current.messages.map((message, messageIndex) =>
        messageIndex === index ? { ...message, [key]: value } : message,
      ),
    }))
  }

  const handleImageUpload = async (
    event: ChangeEvent<HTMLInputElement>,
    applyImage: (encodedImage: string) => void,
  ) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) {
      return
    }

    try {
      const encodedImage = await readFileAsDataUrl(file)
      applyImage(encodedImage)
      setStatus(`Loaded ${file.name}`)
    } catch {
      setStatus(`Failed to read ${file.name}`)
    }
  }

  const handleImport = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) {
      return
    }

    try {
      const text = await file.text()
      const parsed = JSON.parse(text) as Partial<ChatConfig>
      const normalized = normalizeConfig(parsed)
      setConfig(normalized)
      setVisibleMessages(normalized.messages.length)
      setTypingPreviewIndex(-1)
      setStatus(`Imported ${file.name}`)
    } catch {
      setStatus(`Failed to import ${file.name}`)
    }
  }

  const exportConfig = () => {
    const payload = JSON.stringify(config, null, 2)
    const blob = new Blob([payload], { type: 'application/json' })
    downloadBlob(blob, 'chatgeni-config.json')
    setStatus('Exported chatgeni-config.json')
  }

  const exportMP4 = async () => {
    if (!isRenderBridgeReady) {
      setStatus('Render bridge unavailable. Start `go run ./cmd/chatgeni -listen :8080` or point `VITE_RENDER_API_PROXY_TARGET` at the active bridge.')
      return
    }

    setIsRendering(true)
    setStatus('Preparing render request')

    try {
      const payload = await buildRenderPayload(config)
      setStatus('Rendering MP4')

      const response = await fetch(getRenderURL('/api/render'), {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      })

      if (!response.ok) {
        throw new Error(await readRenderError(response))
      }

      const filename = getDownloadFilename(
        response.headers.get('Content-Disposition'),
        `${sanitizeFilename(config.chat_title)}.mp4`,
      )
      const blob = await response.blob()
      downloadBlob(blob, filename)
      setRenderBridgeStatus('ready')
      setStatus(`Rendered ${filename}`)
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Render failed'
      if (message.toLowerCase().includes('fetch')) {
        setRenderBridgeStatus('unavailable')
      }
      setStatus(message)
    } finally {
      setIsRendering(false)
    }
  }

  const renderStatusCopy =
    renderBridgeStatus === 'ready'
      ? 'Render bridge is reachable. MP4 export will post the current config and download the encoded file.'
      : renderBridgeStatus === 'checking'
        ? 'Checking for a render bridge on /api/health.'
        : 'Render bridge unavailable. Start `go run ./cmd/chatgeni -listen :8080` and keep the Vite dev server proxy pointed at it.'

  const wallpaperStyle = {
    backgroundColor: config.background.color,
    backgroundImage: config.background.image
      ? `linear-gradient(rgba(239, 232, 223, ${config.background.overlay_opacity}), rgba(239, 232, 223, ${config.background.overlay_opacity})), url(${config.background.image})`
      : undefined,
  }

  return (
    <div className="app-shell">
      <aside className="control-pane">
        <div className="hero-card">
          <p className="eyebrow">ChatGenI Web</p>
          <h1>Build the whole WhatsApp-style chat setup in the browser.</h1>
          <p className="hero-copy">
            This first web pass keeps the Go JSON schema intact, gives every major setting a control, and
            updates the preview live.
          </p>
          <div className="hero-actions">
            <button type="button" onClick={() => importInputRef.current?.click()}>
              Import JSON
            </button>
            <button type="button" onClick={() => void exportMP4()} disabled={isRendering || !isRenderBridgeReady}>
              {isRendering ? 'Rendering...' : 'Render MP4'}
            </button>
            <button type="button" className="button-secondary" onClick={exportConfig}>
              Export JSON
            </button>
            <button type="button" className="button-secondary" onClick={() => setConfig(normalizeConfig(defaultConfig))}>
              Reset Sample
            </button>
          </div>
          <input ref={importInputRef} type="file" accept=".json,application/json" hidden onChange={handleImport} />
          <div className="status-row">
            <span>{status}</span>
            <span>{formatDuration(totalDurationMS)} timeline</span>
          </div>
        </div>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">Meta</p>
              <h2>Chat Surface</h2>
            </div>
          </div>
          <div className="field-grid two-columns">
            <label>
              <span>Chat title</span>
              <input
                value={config.chat_title}
                onChange={(event) =>
                  updateConfig((current) => ({ ...current, chat_title: event.target.value }))
                }
              />
            </label>
            <label>
              <span>Header subtitle</span>
              <input
                value={config.ui.header_subtitle}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    ui: { ...current.ui, header_subtitle: event.target.value },
                  }))
                }
              />
            </label>
            <label className="full-width">
              <span>Composer placeholder</span>
              <input
                value={config.ui.composer_placeholder}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    ui: { ...current.ui, composer_placeholder: event.target.value },
                  }))
                }
              />
            </label>
          </div>
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">Background</p>
              <h2>Wallpaper</h2>
            </div>
          </div>
          <div className="field-grid two-columns">
            <label>
              <span>Fallback color</span>
              <div className="color-row">
                <input
                  type="color"
                  value={config.background.color}
                  onChange={(event) =>
                    updateConfig((current) => ({
                      ...current,
                      background: { ...current.background, color: event.target.value },
                    }))
                  }
                />
                <input
                  value={config.background.color}
                  onChange={(event) =>
                    updateConfig((current) => ({
                      ...current,
                      background: { ...current.background, color: event.target.value },
                    }))
                  }
                />
              </div>
            </label>
            <label>
              <span>Overlay opacity</span>
              <input
                type="range"
                min="0"
                max="1"
                step="0.01"
                value={config.background.overlay_opacity}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    background: {
                      ...current.background,
                      overlay_opacity: Number(event.target.value),
                    },
                  }))
                }
              />
            </label>
            <label className="full-width">
              <span>Wallpaper URL or data URI</span>
              <input
                value={config.background.image}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    background: { ...current.background, image: event.target.value },
                  }))
                }
              />
            </label>
            <label className="full-width file-field">
              <span>Upload wallpaper</span>
              <input
                type="file"
                accept="image/*"
                onChange={(event) =>
                  handleImageUpload(event, (encodedImage) =>
                    updateConfig((current) => ({
                      ...current,
                      background: { ...current.background, image: encodedImage },
                    })),
                  )
                }
              />
            </label>
          </div>
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">Export</p>
              <h2>Video and Audio</h2>
            </div>
          </div>
          <div className="field-grid three-columns">
            <label>
              <span>Width</span>
              <input
                type="number"
                value={config.video.width}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, width: safeNumber(event.target.value, 1080) },
                  }))
                }
              />
            </label>
            <label>
              <span>Height</span>
              <input
                type="number"
                value={config.video.height}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, height: safeNumber(event.target.value, 1920) },
                  }))
                }
              />
            </label>
            <label>
              <span>FPS</span>
              <input
                type="number"
                value={config.video.fps}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, fps: safeNumber(event.target.value, 30) },
                  }))
                }
              />
            </label>
            <label>
              <span>Default typing ms</span>
              <input
                type="number"
                value={config.video.typing_ms}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, typing_ms: safeNumber(event.target.value, 900) },
                  }))
                }
              />
            </label>
            <label>
              <span>Default hold ms</span>
              <input
                type="number"
                value={config.video.message_hold_ms}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, message_hold_ms: safeNumber(event.target.value, 1600) },
                  }))
                }
              />
            </label>
            <label>
              <span>Ending hold ms</span>
              <input
                type="number"
                value={config.video.ending_hold_ms}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    video: { ...current.video, ending_hold_ms: safeNumber(event.target.value, 2200) },
                  }))
                }
              />
            </label>
            <label className="full-width">
              <span>Audio path or label</span>
              <input
                value={config.audio.path}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    audio: { ...current.audio, path: event.target.value },
                  }))
                }
              />
            </label>
            <label>
              <span>Audio volume</span>
              <input
                type="number"
                min="0"
                max="2"
                step="0.05"
                value={config.audio.volume}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    audio: { ...current.audio, volume: safeNumber(event.target.value, 0.85) },
                  }))
                }
              />
            </label>
            <label className="checkbox-field">
              <span>Loop audio</span>
              <input
                type="checkbox"
                checked={config.audio.loop}
                onChange={(event) =>
                  updateConfig((current) => ({
                    ...current,
                    audio: { ...current.audio, loop: event.target.checked },
                  }))
                }
              />
            </label>
          </div>
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">People</p>
              <h2>Participants</h2>
            </div>
            <button
              type="button"
              className="button-secondary"
              onClick={() =>
                updateConfig((current) => ({
                  ...current,
                  participants: [
                    ...current.participants,
                    createParticipant(
                      current.participants.length,
                      current.participants.some((participant) => participant.side === 'left') ? 'right' : 'left',
                    ),
                  ],
                }))
              }
            >
              Add participant
            </button>
          </div>
          <div className="stack-list">
            {config.participants.map((participant, index) => (
              <article key={`${participant.id}-${index}`} className="item-card">
                <div className="item-card-header">
                  <h3>{participant.display_name || participant.id}</h3>
                  <button
                    type="button"
                    className="button-danger"
                    disabled={config.participants.length <= 2}
                    onClick={() =>
                      updateConfig((current) => ({
                        ...current,
                        participants:
                          current.participants.length > 2
                            ? current.participants.filter((_, participantIndex) => participantIndex !== index)
                            : current.participants,
                        messages: current.messages.map((message) =>
                          message.sender === participant.id
                            ? {
                                ...message,
                                sender:
                                  current.participants.find((_, participantIndex) => participantIndex !== index)?.id ??
                                  participant.id,
                              }
                            : message,
                        ),
                      }))
                    }
                  >
                    Remove
                  </button>
                </div>
                <div className="field-grid two-columns">
                  <label>
                    <span>ID</span>
                    <input value={participant.id} onChange={(event) => updateParticipant(index, 'id', event.target.value)} />
                  </label>
                  <label>
                    <span>Display name</span>
                    <input
                      value={participant.display_name}
                      onChange={(event) => updateParticipant(index, 'display_name', event.target.value)}
                    />
                  </label>
                  <label>
                    <span>Side</span>
                    <select
                      value={participant.side}
                      onChange={(event) => updateParticipant(index, 'side', event.target.value as Side)}
                    >
                      <option value="left">Left</option>
                      <option value="right">Right</option>
                    </select>
                  </label>
                  <label>
                    <span>Avatar color</span>
                    <div className="color-row">
                      <input
                        type="color"
                        value={participant.avatar_color}
                        onChange={(event) => updateParticipant(index, 'avatar_color', event.target.value)}
                      />
                      <input
                        value={participant.avatar_color}
                        onChange={(event) => updateParticipant(index, 'avatar_color', event.target.value)}
                      />
                    </div>
                  </label>
                  <label className="full-width">
                    <span>Avatar image URL or data URI</span>
                    <input
                      value={participant.avatar_image}
                      onChange={(event) => updateParticipant(index, 'avatar_image', event.target.value)}
                    />
                  </label>
                  <label className="full-width file-field">
                    <span>Upload avatar</span>
                    <input
                      type="file"
                      accept="image/*"
                      onChange={(event) =>
                        handleImageUpload(event, (encodedImage) =>
                          updateParticipant(index, 'avatar_image', encodedImage),
                        )
                      }
                    />
                  </label>
                </div>
              </article>
            ))}
          </div>
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">Conversation</p>
              <h2>Messages</h2>
            </div>
            <button
              type="button"
              className="button-secondary"
              onClick={() =>
                updateConfig((current) => ({
                  ...current,
                  messages: [...current.messages, createMessage(current.participants[0]?.id ?? 'person-1')],
                }))
              }
            >
              Add message
            </button>
          </div>
          <div className="stack-list">
            {config.messages.map((message, index) => (
              <article key={`${message.sender}-${index}`} className="item-card">
                <div className="item-card-header">
                  <h3>Message {index + 1}</h3>
                  <button
                    type="button"
                    className="button-danger"
                    disabled={config.messages.length <= 1}
                    onClick={() =>
                      updateConfig((current) => ({
                        ...current,
                        messages:
                          current.messages.length > 1
                            ? current.messages.filter((_, messageIndex) => messageIndex !== index)
                            : current.messages,
                      }))
                    }
                  >
                    Remove
                  </button>
                </div>
                <div className="field-grid two-columns">
                  <label>
                    <span>Sender</span>
                    <select
                      value={message.sender}
                      onChange={(event) => updateMessage(index, 'sender', event.target.value)}
                    >
                      {config.participants.map((participant) => (
                        <option key={participant.id} value={participant.id}>
                          {participant.display_name || participant.id}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    <span>Timestamp</span>
                    <input
                      value={message.timestamp}
                      onChange={(event) => updateMessage(index, 'timestamp', event.target.value)}
                    />
                  </label>
                  <label className="full-width">
                    <span>Text</span>
                    <textarea
                      rows={4}
                      value={message.text}
                      onChange={(event) => updateMessage(index, 'text', event.target.value)}
                    />
                  </label>
                  <label>
                    <span>Typing ms</span>
                    <input
                      type="number"
                      value={message.typing_ms}
                      onChange={(event) =>
                        updateMessage(index, 'typing_ms', safeNumber(event.target.value, config.video.typing_ms))
                      }
                    />
                  </label>
                  <label>
                    <span>Hold ms</span>
                    <input
                      type="number"
                      value={message.hold_ms}
                      onChange={(event) =>
                        updateMessage(index, 'hold_ms', safeNumber(event.target.value, config.video.message_hold_ms))
                      }
                    />
                  </label>
                  <label>
                    <span>Pause before ms</span>
                    <input
                      type="number"
                      value={message.pause_before_ms}
                      onChange={(event) =>
                        updateMessage(index, 'pause_before_ms', safeNumber(event.target.value, 0))
                      }
                    />
                  </label>
                  <label>
                    <span>Pause after ms</span>
                    <input
                      type="number"
                      value={message.pause_after_ms}
                      onChange={(event) =>
                        updateMessage(index, 'pause_after_ms', safeNumber(event.target.value, 0))
                      }
                    />
                  </label>
                  <label className="checkbox-field full-width">
                    <span>Show typing animation before this message</span>
                    <input
                      type="checkbox"
                      checked={message.show_typing}
                      onChange={(event) => updateMessage(index, 'show_typing', event.target.checked)}
                    />
                  </label>
                </div>
              </article>
            ))}
          </div>
        </section>
      </aside>

      <main className="preview-pane">
        <section className="preview-toolbar panel">
          <div className="panel-heading">
            <div>
              <p className="panel-kicker">Preview</p>
              <h2>Phone Frame</h2>
            </div>
          </div>
          <div className="field-grid three-columns">
            <label>
              <span>Visible messages</span>
              <input
                type="range"
                min="0"
                max={config.messages.length}
                value={visibleMessages}
                onChange={(event) => setVisibleMessages(Number(event.target.value))}
              />
            </label>
            <label>
              <span>Typing bubble index</span>
              <select value={typingPreviewIndex} onChange={(event) => setTypingPreviewIndex(Number(event.target.value))}>
                <option value={-1}>None</option>
                {config.messages.map((message, index) => (
                  <option key={`${message.sender}-typing-${index}`} value={index}>
                    {index + 1}. {participantsById[message.sender]?.display_name || message.sender}
                  </option>
                ))}
              </select>
            </label>
            <div className="preview-stats">
              <span>{config.messages.length} messages</span>
              <span>
                {config.video.width}x{config.video.height} @ {config.video.fps}fps
              </span>
            </div>
          </div>
        </section>

        <section className="phone-stage">
          <div className="phone-shell">
            <div className="phone-screen">
              <div className="chat-surface" style={wallpaperStyle}>
                <header className="chat-header">
                  <div className="status-strip">
                    <span>9:41</span>
                    <div className="status-icons">
                      <span>LTE</span>
                      <span>100%</span>
                    </div>
                  </div>
                  <div className="chat-header-main">
                    <div className="header-leading">
                      <span className="nav-back">‹</span>
                      <div className="avatar avatar-large" style={{ backgroundColor: leftParticipant?.avatar_color }}>
                        {leftParticipant?.avatar_image ? (
                          <img src={leftParticipant.avatar_image} alt={leftParticipant.display_name} />
                        ) : (
                          <span>{initials(leftParticipant?.display_name ?? 'C')}</span>
                        )}
                      </div>
                    </div>
                    <div className="chat-title-stack">
                      <strong>{config.chat_title}</strong>
                      <span>{config.ui.header_subtitle}</span>
                    </div>
                    <div className="header-actions">
                      <span className="header-action">◫</span>
                      <span className="header-action">✆</span>
                      <span className="header-action">⋯</span>
                    </div>
                  </div>
                </header>

                <div className="message-column">
                  {previewMessages.map((message, index) => {
                    const participant = participantsById[message.sender] ?? leftParticipant
                    const rightAligned = participant?.side === 'right'

                    return (
                      <div
                        key={`${message.sender}-${index}`}
                        className={`message-row ${rightAligned ? 'message-row-right' : 'message-row-left'}`}
                      >
                        <div className={`bubble ${rightAligned ? 'bubble-right' : 'bubble-left'}`}>
                          {!rightAligned && (
                            <div className="bubble-name">{participant?.display_name || participant?.id}</div>
                          )}
                          <p>{message.text}</p>
                          <div className="bubble-meta">
                            <span>{message.timestamp}</span>
                            {rightAligned && <span className="ticks">✓✓</span>}
                          </div>
                        </div>
                      </div>
                    )
                  })}

                  {typingParticipant && typingMessage && (
                    <div
                      className={`message-row ${
                        typingParticipant.side === 'right' ? 'message-row-right' : 'message-row-left'
                      }`}
                    >
                      <div className={`bubble ${typingParticipant.side === 'right' ? 'bubble-right' : 'bubble-left'}`}>
                        <div className="typing-dots">
                          <span />
                          <span />
                          <span />
                        </div>
                      </div>
                    </div>
                  )}
                </div>

                <footer className="composer">
                  <button type="button" className="composer-plus">
                    ＋
                  </button>
                  <div className="composer-pill">
                    <span className="composer-placeholder">{config.ui.composer_placeholder}</span>
                    <div className="composer-tray">
                      <span>⌁</span>
                      <span>◌</span>
                    </div>
                  </div>
                  <button type="button" className="voice-button">
                    ⌁
                  </button>
                </footer>
              </div>
            </div>
          </div>

          <div className="phone-side-notes">
            <article className="mini-card">
              <h3>Config coverage</h3>
              <p>Participants, per-message timing, resolution, fps, wallpaper, overlay, audio flags, and UI copy are editable.</p>
            </article>
            <article className="mini-card">
              <h3>Current export status</h3>
              <p>{renderStatusCopy}</p>
            </article>
            <article className="mini-card">
              <h3>Active contact</h3>
              <p>{rightParticipant?.display_name || rightParticipant?.id}</p>
            </article>
          </div>
        </section>
      </main>
    </div>
  )
}

export default App
