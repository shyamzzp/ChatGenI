package render

import (
	"fmt"
	"image"
	"image/color"
	imagedraw "image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/shyamzzp/chatgeni/internal/chat"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	headerHeight   = 150
	footerHeight   = 144
	screenPadding  = 36
	contentPadding = 28
	lineGap        = 12
	messageGap     = 18
	avatarSize     = 42
	avatarLane     = 54
)

type Renderer struct {
	spec            *chat.Spec
	fonts           fontSet
	timeline        []frameState
	bodyTop         int
	bodyBottom      int
	backgroundImage image.Image
	avatars         map[string]image.Image
}

type fontSet struct {
	header font.Face
	name   font.Face
	body   font.Face
	time   font.Face
	input  font.Face
}

type frameState struct {
	visibleMessages int
	typingIndex     int
	typingPulse     float64
}

type bubbleLayout struct {
	message     chat.Message
	participant chat.Participant
	lines       []string
	textWidth   int
	width       int
	height      int
}

func New(spec *chat.Spec) (*Renderer, error) {
	fonts, err := loadFonts(spec.Video.Height)
	if err != nil {
		return nil, err
	}

	renderer := &Renderer{
		spec:       spec,
		fonts:      fonts,
		timeline:   buildTimeline(spec),
		bodyTop:    headerHeight + 24,
		bodyBottom: spec.Video.Height - footerHeight - 24,
		avatars:    map[string]image.Image{},
	}

	if spec.Background.Image != "" {
		bg, err := loadImage(spec.Background.Image)
		if err != nil {
			return nil, fmt.Errorf("load background image: %w", err)
		}
		renderer.backgroundImage = bg
	}

	for _, participant := range spec.Participants {
		if participant.AvatarImage == "" {
			continue
		}
		img, err := loadImage(participant.AvatarImage)
		if err != nil {
			return nil, fmt.Errorf("load avatar image for %s: %w", participant.ID, err)
		}
		renderer.avatars[participant.ID] = img
	}

	return renderer, nil
}

func (r *Renderer) RenderFrames(dir string) error {
	for i, state := range r.timeline {
		img := image.NewRGBA(image.Rect(0, 0, r.spec.Video.Width, r.spec.Video.Height))
		r.drawBackground(img)
		r.drawHeader(img)
		r.drawFooter(img)
		r.drawConversation(img, state)

		framePath := filepath.Join(dir, fmt.Sprintf("frame_%05d.png", i))
		file, err := os.Create(framePath)
		if err != nil {
			return err
		}
		if err := png.Encode(file, img); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}

func buildTimeline(spec *chat.Spec) []frameState {
	var timeline []frameState
	for idx, message := range spec.Messages {
		for frame := 0; frame < msToFrames(message.PauseBeforeMS, spec.Video.FPS); frame++ {
			timeline = append(timeline, frameState{visibleMessages: idx, typingIndex: -1})
		}

		typingFrames := msToFrames(spec.EffectiveTypingMS(message), spec.Video.FPS)
		if typingFrames > 0 {
			for frame := 0; frame < typingFrames; frame++ {
				timeline = append(timeline, frameState{
					visibleMessages: idx,
					typingIndex:     idx,
					typingPulse:     float64(frame) / math.Max(1, float64(typingFrames)),
				})
			}
		}

		for frame := 0; frame < msToFrames(spec.EffectiveHoldMS(message), spec.Video.FPS); frame++ {
			timeline = append(timeline, frameState{visibleMessages: idx + 1, typingIndex: -1})
		}

		for frame := 0; frame < msToFrames(message.PauseAfterMS, spec.Video.FPS); frame++ {
			timeline = append(timeline, frameState{visibleMessages: idx + 1, typingIndex: -1})
		}
	}

	for frame := 0; frame < msToFrames(spec.Video.EndingHoldMS, spec.Video.FPS); frame++ {
		timeline = append(timeline, frameState{visibleMessages: len(spec.Messages), typingIndex: -1})
	}

	if len(timeline) == 0 {
		timeline = append(timeline, frameState{visibleMessages: len(spec.Messages), typingIndex: -1})
	}
	return timeline
}

func msToFrames(ms, fps int) int {
	if ms <= 0 {
		return 0
	}
	frames := int(math.Round(float64(ms) * float64(fps) / 1000))
	if frames < 1 {
		return 1
	}
	return frames
}

func loadFonts(height int) (fontSet, error) {
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return fontSet{}, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return fontSet{}, err
	}

	scale := float64(height) / 1920.0
	makeFace := func(parsed *opentype.Font, size float64) (font.Face, error) {
		return opentype.NewFace(parsed, &opentype.FaceOptions{
			Size:    size * scale,
			DPI:     144,
			Hinting: font.HintingFull,
		})
	}

	header, err := makeFace(bold, 22)
	if err != nil {
		return fontSet{}, err
	}
	name, err := makeFace(bold, 18)
	if err != nil {
		return fontSet{}, err
	}
	body, err := makeFace(regular, 18)
	if err != nil {
		return fontSet{}, err
	}
	timeFace, err := makeFace(regular, 12)
	if err != nil {
		return fontSet{}, err
	}
	input, err := makeFace(regular, 18)
	if err != nil {
		return fontSet{}, err
	}

	return fontSet{header: header, name: name, body: body, time: timeFace, input: input}, nil
}

func (r *Renderer) drawBackground(img *image.RGBA) {
	base := parseHexColor(r.spec.Background.Color, color.RGBA{239, 232, 223, 255})
	fillRect(img, img.Bounds(), base)
	if r.backgroundImage != nil {
		drawImageCover(img, img.Bounds(), r.backgroundImage)
		overlayAlpha := uint8(r.spec.Background.OverlayOpacity * 255)
		fillRect(img, img.Bounds(), color.NRGBA{239, 232, 223, overlayAlpha})
	}
	pattern := color.RGBA{220, 214, 205, 255}
	for y := 0; y < r.spec.Video.Height; y += 140 {
		for x := 0; x < r.spec.Video.Width; x += 140 {
			drawCircle(img, x+24, y+24, 10, pattern)
			drawLine(img, x+52, y+36, x+92, y+72, pattern)
			drawLine(img, x+34, y+92, x+84, y+108, pattern)
		}
	}
}

func (r *Renderer) drawHeader(img *image.RGBA) {
	fillRect(img, image.Rect(0, 0, r.spec.Video.Width, headerHeight), color.RGBA{18, 140, 126, 255})

	title := r.spec.ChatTitle
	subtitle := r.spec.UI.HeaderSubtitle
	if subtitle == "" {
		subtitle = fmt.Sprintf("%d participants", len(r.spec.Participants))
		if len(r.spec.Participants) == 2 {
			subtitle = "online"
		}
	}

	lead := r.spec.Participants[0]
	r.drawAvatarOrFallback(img, lead, image.Rect(44, 40, 112, 108))
	drawText(img, r.fonts.header, title, 138, 62, color.White)
	drawText(img, r.fonts.body, subtitle, 138, 96, color.RGBA{219, 247, 241, 255})
	drawText(img, r.fonts.body, "Search", r.spec.Video.Width-250, 78, color.White)
	drawText(img, r.fonts.body, "More", r.spec.Video.Width-118, 78, color.White)
}

func (r *Renderer) drawFooter(img *image.RGBA) {
	footerRect := image.Rect(0, r.spec.Video.Height-footerHeight, r.spec.Video.Width, r.spec.Video.Height)
	fillRect(img, footerRect, color.RGBA{239, 232, 223, 255})

	inputRect := image.Rect(28, r.spec.Video.Height-footerHeight+26, r.spec.Video.Width-128, r.spec.Video.Height-30)
	fillRoundedRect(img, inputRect, 38, color.White)
	drawText(img, r.fonts.input, r.spec.UI.ComposerPlaceholder, inputRect.Min.X+34, inputRect.Min.Y+46, color.RGBA{110, 110, 110, 255})
	drawText(img, r.fonts.body, "Add", inputRect.Max.X-54, inputRect.Min.Y+48, color.RGBA{104, 104, 104, 255})

	drawCircle(img, r.spec.Video.Width-68, r.spec.Video.Height-74, 40, color.RGBA{18, 140, 126, 255})
	drawCenteredText(img, r.fonts.body, "Mic", r.spec.Video.Width-68, r.spec.Video.Height-64, color.White)
}

func (r *Renderer) drawConversation(img *image.RGBA, state frameState) {
	maxBubbleWidth := int(float64(r.spec.Video.Width) * 0.62)

	var layouts []bubbleLayout
	for i := 0; i < state.visibleMessages; i++ {
		layouts = append(layouts, r.layoutMessage(r.spec.Messages[i], maxBubbleWidth))
	}
	if state.typingIndex >= 0 {
		layouts = append(layouts, r.layoutTyping(r.spec.Messages[state.typingIndex], maxBubbleWidth))
	}

	totalHeight := 0
	for _, layout := range layouts {
		totalHeight += layout.height + messageGap
	}
	if totalHeight > 0 {
		totalHeight -= messageGap
	}

	availableHeight := r.bodyBottom - r.bodyTop
	scroll := 0
	if totalHeight > availableHeight {
		scroll = totalHeight - availableHeight
	}

	y := r.bodyTop - scroll
	for idx, layout := range layouts {
		x := screenPadding + avatarLane
		avatarRect := image.Rect(screenPadding, y+layout.height-avatarSize, screenPadding+avatarSize, y+layout.height)
		if layout.participant.Side == "right" {
			x = r.spec.Video.Width - screenPadding - avatarLane - layout.width
			avatarRect = image.Rect(r.spec.Video.Width-screenPadding-avatarSize, y+layout.height-avatarSize, r.spec.Video.Width-screenPadding, y+layout.height)
		}
		rect := image.Rect(x, y, x+layout.width, y+layout.height)
		r.drawParticipantAvatar(img, avatarRect, layout.participant)
		r.drawBubble(img, rect, layout, state, idx == len(layouts)-1 && state.typingIndex >= 0)
		y += layout.height + messageGap
	}
}

func (r *Renderer) layoutMessage(message chat.Message, maxBubbleWidth int) bubbleLayout {
	participant := r.spec.ParticipantByID(message.Sender)
	maxTextWidth := maxBubbleWidth - contentPadding*2
	lines, width := wrapText(r.fonts.body, message.Text, maxTextWidth)
	timeWidth := textWidth(r.fonts.time, message.Timestamp)
	if width < timeWidth+42 {
		width = timeWidth + 42
	}
	if participant.Side == "left" {
		width = max(width, textWidth(r.fonts.name, participant.DisplayName))
	}

	textHeight := len(lines) * lineHeight(r.fonts.body)
	height := contentPadding*2 + textHeight + 22
	if participant.Side == "left" {
		height += 24
	}
	return bubbleLayout{
		message:     message,
		participant: participant,
		lines:       lines,
		textWidth:   width,
		width:       width + contentPadding*2,
		height:      height,
	}
}

func (r *Renderer) layoutTyping(message chat.Message, maxBubbleWidth int) bubbleLayout {
	participant := r.spec.ParticipantByID(message.Sender)
	width := max(110, textWidth(r.fonts.name, participant.DisplayName))
	if width > maxBubbleWidth-contentPadding*2 {
		width = maxBubbleWidth - contentPadding*2
	}
	height := 84
	if participant.Side == "left" {
		height = 108
	}
	return bubbleLayout{
		message: chat.Message{
			Sender:    message.Sender,
			Text:      "",
			Timestamp: "typing...",
		},
		participant: participant,
		textWidth:   width,
		width:       width + contentPadding*2,
		height:      height,
	}
}

func (r *Renderer) drawBubble(img *image.RGBA, rect image.Rectangle, layout bubbleLayout, state frameState, isTyping bool) {
	leftBubble := parseHexColor("#ffffff", color.RGBA{255, 255, 255, 255})
	rightBubble := parseHexColor("#dcf8c6", color.RGBA{220, 248, 198, 255})
	bubbleColor := leftBubble
	if layout.participant.Side == "right" {
		bubbleColor = rightBubble
	}

	fillRoundedRect(img, rect, 28, bubbleColor)
	drawBubbleTail(img, rect, layout.participant.Side, bubbleColor)

	if layout.participant.Side == "left" {
		drawText(img, r.fonts.name, layout.participant.DisplayName, rect.Min.X+contentPadding, rect.Min.Y+32, color.RGBA{20, 108, 96, 255})
	}

	contentTop := rect.Min.Y + contentPadding
	if layout.participant.Side == "left" {
		contentTop += 24
	}

	if isTyping {
		r.drawTypingDots(img, rect, state.typingPulse)
		drawText(img, r.fonts.time, layout.message.Timestamp, rect.Max.X-contentPadding-textWidth(r.fonts.time, layout.message.Timestamp), rect.Max.Y-18, color.RGBA{102, 119, 128, 255})
		return
	}

	for i, line := range layout.lines {
		y := contentTop + i*lineHeight(r.fonts.body)
		drawText(img, r.fonts.body, line, rect.Min.X+contentPadding, y+18, color.RGBA{17, 27, 33, 255})
	}
	drawText(img, r.fonts.time, layout.message.Timestamp, rect.Max.X-contentPadding-textWidth(r.fonts.time, layout.message.Timestamp), rect.Max.Y-18, color.RGBA{102, 119, 128, 255})
}

func (r *Renderer) drawTypingDots(img *image.RGBA, rect image.Rectangle, pulse float64) {
	centerY := rect.Min.Y + rect.Dy()/2
	startX := rect.Min.X + contentPadding + 8
	for i := 0; i < 3; i++ {
		alpha := uint8(100 + 120*math.Abs(math.Sin((pulse+float64(i)*0.18)*math.Pi*2)))
		drawCircle(img, startX+i*28, centerY, 7, color.RGBA{102, 119, 128, alpha})
	}
}

func (r *Renderer) drawParticipantAvatar(img *image.RGBA, rect image.Rectangle, participant chat.Participant) {
	r.drawAvatarOrFallback(img, participant, rect)
}

func (r *Renderer) drawAvatarOrFallback(img *image.RGBA, participant chat.Participant, rect image.Rectangle) {
	if avatar, ok := r.avatars[participant.ID]; ok {
		drawCircularImage(img, rect, avatar)
		return
	}

	radius := min(rect.Dx(), rect.Dy()) / 2
	centerX := rect.Min.X + rect.Dx()/2
	centerY := rect.Min.Y + rect.Dy()/2
	drawCircle(img, centerX, centerY, radius, parseHexColor(participant.AvatarColor, color.RGBA{117, 211, 170, 255}))
	drawCenteredText(img, r.fonts.body, strings.ToUpper(initials(participant.DisplayName)), centerX, centerY+8, color.White)
}

func wrapText(face font.Face, text string, maxWidth int) ([]string, int) {
	paragraphs := strings.Split(text, "\n")
	var lines []string
	maxLineWidth := 0

	for _, paragraph := range paragraphs {
		if strings.TrimSpace(paragraph) == "" {
			lines = append(lines, "")
			continue
		}
		words := strings.Fields(paragraph)
		current := words[0]
		for _, word := range words[1:] {
			candidate := current + " " + word
			if textWidth(face, candidate) <= maxWidth {
				current = candidate
				continue
			}
			lines = append(lines, current)
			maxLineWidth = max(maxLineWidth, textWidth(face, current))
			current = word
		}
		lines = append(lines, current)
		maxLineWidth = max(maxLineWidth, textWidth(face, current))
	}

	if len(lines) == 0 {
		lines = []string{text}
		maxLineWidth = textWidth(face, text)
	}
	return lines, maxLineWidth
}

func textWidth(face font.Face, value string) int {
	d := font.Drawer{Face: face}
	return d.MeasureString(value).Ceil()
}

func lineHeight(face font.Face) int {
	return (face.Metrics().Height + fixed.I(lineGap)).Ceil()
}

func drawText(img *image.RGBA, face font.Face, text string, x, y int, clr color.Color) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(clr),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func drawCenteredText(img *image.RGBA, face font.Face, text string, centerX, y int, clr color.Color) {
	width := textWidth(face, text)
	drawText(img, face, text, centerX-width/2, y, clr)
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, clr color.Color) {
	dx := int(math.Abs(float64(x1 - x0)))
	dy := -int(math.Abs(float64(y1 - y0)))
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		if image.Pt(x0, y0).In(img.Bounds()) {
			img.Set(x0, y0, clr)
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func drawCircle(img *image.RGBA, centerX, centerY, radius int, clr color.Color) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				px := centerX + x
				py := centerY + y
				if image.Pt(px, py).In(img.Bounds()) {
					img.Set(px, py, clr)
				}
			}
		}
	}
}

func fillRoundedRect(img *image.RGBA, rect image.Rectangle, radius int, clr color.Color) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if insideRoundedRect(rect, x, y, radius) {
				img.Set(x, y, clr)
			}
		}
	}
}

func fillRect(img *image.RGBA, rect image.Rectangle, clr color.Color) {
	imagedraw.Draw(img, rect, image.NewUniform(clr), image.Point{}, imagedraw.Over)
}

func insideRoundedRect(rect image.Rectangle, x, y, radius int) bool {
	if x >= rect.Min.X+radius && x < rect.Max.X-radius {
		return true
	}
	if y >= rect.Min.Y+radius && y < rect.Max.Y-radius {
		return true
	}

	corners := []image.Point{
		{rect.Min.X + radius, rect.Min.Y + radius},
		{rect.Max.X - radius - 1, rect.Min.Y + radius},
		{rect.Min.X + radius, rect.Max.Y - radius - 1},
		{rect.Max.X - radius - 1, rect.Max.Y - radius - 1},
	}
	for _, c := range corners {
		dx := x - c.X
		dy := y - c.Y
		if dx*dx+dy*dy <= radius*radius {
			return true
		}
	}
	return false
}

func drawBubbleTail(img *image.RGBA, rect image.Rectangle, side string, clr color.Color) {
	if side == "right" {
		for y := 0; y < 24; y++ {
			for x := 0; x < 18-y/2; x++ {
				px := rect.Max.X - 4 + x
				py := rect.Min.Y + 18 + y
				if image.Pt(px, py).In(img.Bounds()) {
					img.Set(px, py, clr)
				}
			}
		}
		return
	}

	for y := 0; y < 24; y++ {
		for x := 0; x < 18-y/2; x++ {
			px := rect.Min.X - x + 3
			py := rect.Min.Y + 18 + y
			if image.Pt(px, py).In(img.Bounds()) {
				img.Set(px, py, clr)
			}
		}
	}
}

func parseHexColor(value string, fallback color.RGBA) color.RGBA {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 {
		return fallback
	}
	var r, g, b uint8
	_, err := fmt.Sscanf(value, "%02x%02x%02x", &r, &g, &b)
	if err != nil {
		return fallback
	}
	return color.RGBA{r, g, b, 255}
}

func initials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "C"
	}
	if len(parts) == 1 {
		return strings.ToUpper(string([]rune(parts[0])[0]))
	}
	return strings.ToUpper(string([]rune(parts[0])[0]) + string([]rune(parts[1])[0]))
}
