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
	baseCanvasHeight        = 1920
	baseHeaderHeight        = 176
	baseFooterHeight        = 152
	baseScreenPadding       = 30
	baseBubblePaddingX      = 26
	baseBubblePaddingTop    = 24
	baseBubblePaddingBottom = 18
	baseLineGap             = 8
	baseMessageGap          = 12
	phoneScreenAspect       = 9.0 / 18.5
)

type Renderer struct {
	spec            *chat.Spec
	fonts           fontSet
	timeline        []frameState
	bodyTop         int
	bodyBottom      int
	scale           float64
	backgroundImage image.Image
	avatars         map[string]image.Image
	shellRect       image.Rectangle
	screenRect      image.Rectangle
	chatRect        image.Rectangle
}

type fontSet struct {
	status   font.Face
	header   font.Face
	subtitle font.Face
	name     font.Face
	body     font.Face
	time     font.Face
	input    font.Face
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
	shellRect, screenRect, chatRect := computePhoneLayout(spec.Video.Width, spec.Video.Height)
	fonts, err := loadFonts(chatRect.Dy())
	if err != nil {
		return nil, err
	}

	scale := float64(chatRect.Dy()) / baseCanvasHeight

	renderer := &Renderer{
		spec:       spec,
		fonts:      fonts,
		timeline:   buildTimeline(spec),
		scale:      scale,
		bodyTop:    int(math.Round(float64(baseHeaderHeight+20) * scale)),
		bodyBottom: chatRect.Dy() - int(math.Round(float64(baseFooterHeight+20)*scale)),
		avatars:    map[string]image.Image{},
		shellRect:  shellRect,
		screenRect: screenRect,
		chatRect:   chatRect,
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

func (r *Renderer) px(value int) int {
	return max(1, int(math.Round(float64(value)*r.scale)))
}

func (r *Renderer) RenderFrames(dir string) error {
	for i, state := range r.timeline {
		img := image.NewRGBA(image.Rect(0, 0, r.spec.Video.Width, r.spec.Video.Height))
		r.drawPhoneFrame(img)

		surface := image.NewRGBA(image.Rect(0, 0, r.chatRect.Dx(), r.chatRect.Dy()))
		r.drawBackground(surface)
		r.drawHeader(surface)
		r.drawFooter(surface)
		r.drawConversation(surface, state)
		drawRoundedImage(img, r.chatRect, surface, r.px(26))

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

func computePhoneLayout(width, height int) (image.Rectangle, image.Rectangle, image.Rectangle) {
	screenMaxWidth := int(math.Round(float64(width) * 0.68))
	screenMaxHeight := int(math.Round(float64(height) * 0.84))

	screenWidth := min(screenMaxWidth, int(math.Round(float64(screenMaxHeight)*phoneScreenAspect)))
	screenHeight := int(math.Round(float64(screenWidth) / phoneScreenAspect))

	screenX := (width - screenWidth) / 2
	screenY := (height - screenHeight) / 2
	screenRect := image.Rect(screenX, screenY, screenX+screenWidth, screenY+screenHeight)

	shellPadX := max(12, int(math.Round(float64(screenWidth)*0.05)))
	shellPadY := max(12, int(math.Round(float64(screenWidth)*0.05)))
	shellRect := image.Rect(
		screenRect.Min.X-shellPadX,
		screenRect.Min.Y-shellPadY,
		screenRect.Max.X+shellPadX,
		screenRect.Max.Y+shellPadY,
	)

	screenPadding := max(8, int(math.Round(float64(screenWidth)*0.027)))
	chatRect := image.Rect(
		screenRect.Min.X+screenPadding,
		screenRect.Min.Y+screenPadding,
		screenRect.Max.X-screenPadding,
		screenRect.Max.Y-screenPadding,
	)

	return shellRect, screenRect, chatRect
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

	scale := float64(height) / baseCanvasHeight
	makeFace := func(parsed *opentype.Font, size float64) (font.Face, error) {
		return opentype.NewFace(parsed, &opentype.FaceOptions{
			Size:    size * scale,
			DPI:     144,
			Hinting: font.HintingFull,
		})
	}

	status, err := makeFace(bold, 15)
	if err != nil {
		return fontSet{}, err
	}
	header, err := makeFace(bold, 19)
	if err != nil {
		return fontSet{}, err
	}
	subtitle, err := makeFace(regular, 13)
	if err != nil {
		return fontSet{}, err
	}
	name, err := makeFace(bold, 14)
	if err != nil {
		return fontSet{}, err
	}
	body, err := makeFace(regular, 17)
	if err != nil {
		return fontSet{}, err
	}
	timeFace, err := makeFace(regular, 11.5)
	if err != nil {
		return fontSet{}, err
	}
	input, err := makeFace(regular, 18)
	if err != nil {
		return fontSet{}, err
	}

	return fontSet{
		status:   status,
		header:   header,
		subtitle: subtitle,
		name:     name,
		body:     body,
		time:     timeFace,
		input:    input,
	}, nil
}

func (r *Renderer) drawBackground(img *image.RGBA) {
	base := parseHexColor(r.spec.Background.Color, color.RGBA{239, 231, 221, 255})
	fillRect(img, img.Bounds(), base)
	if r.backgroundImage != nil {
		drawImageCover(img, img.Bounds(), r.backgroundImage)
		overlayAlpha := uint8(r.spec.Background.OverlayOpacity * 255)
		overlayRect(img, img.Bounds(), color.NRGBA{239, 231, 221, overlayAlpha})
	}
	if r.backgroundImage == nil {
		r.drawWallpaperPattern(img)
	}
}

func (r *Renderer) drawHeader(img *image.RGBA) {
	headerHeight := r.px(baseHeaderHeight)
	statusHeight := r.px(40)
	width := img.Bounds().Dx()
	overlayRect(img, image.Rect(0, 0, width, headerHeight), color.NRGBA{244, 241, 236, 235})
	overlayRect(img, image.Rect(0, 0, width, headerHeight), color.NRGBA{255, 255, 255, 58})

	title := r.spec.ChatTitle
	subtitle := r.spec.UI.HeaderSubtitle
	if subtitle == "" {
		subtitle = fmt.Sprintf("%d participants", len(r.spec.Participants))
		if len(r.spec.Participants) == 2 {
			subtitle = "online"
		}
	}

	drawText(img, r.fonts.status, "9:41", r.px(40), r.px(28), color.RGBA{24, 34, 39, 255})
	r.drawStatusIndicators(img, width-r.px(98), r.px(21), color.RGBA{24, 34, 39, 255})

	rowTop := statusHeight + r.px(8)
	iconY := rowTop + r.px(30)
	r.drawBackArrow(img, r.px(32), iconY, color.RGBA{13, 143, 114, 255})

	lead := r.spec.Participants[0]
	avatarRect := image.Rect(r.px(78), rowTop+r.px(6), r.px(126), rowTop+r.px(54))
	r.drawAvatarOrFallback(img, lead, avatarRect)

	textX := avatarRect.Max.X + r.px(16)
	drawText(img, r.fonts.header, title, textX, rowTop+r.px(26), color.RGBA{23, 33, 41, 255})
	drawText(img, r.fonts.subtitle, subtitle, textX, rowTop+r.px(48), color.RGBA{99, 109, 118, 255})

	rightY := rowTop + r.px(28)
	iconColor := color.RGBA{13, 143, 114, 255}
	r.drawActionChip(img, width-r.px(166), rightY, r.px(18), color.NRGBA{13, 143, 114, 20})
	r.drawVideoIcon(img, width-r.px(166), rightY, iconColor)
	r.drawActionChip(img, width-r.px(110), rightY, r.px(18), color.NRGBA{13, 143, 114, 20})
	r.drawPhoneIcon(img, width-r.px(110), rightY, iconColor)
	r.drawActionChip(img, width-r.px(54), rightY, r.px(18), color.NRGBA{13, 143, 114, 20})
	r.drawMenuDots(img, width-r.px(54), rightY-r.px(10), color.RGBA{91, 104, 110, 255})
	overlayRect(img, image.Rect(0, headerHeight-r.px(1), width, headerHeight), color.NRGBA{57, 69, 73, 24})
}

func (r *Renderer) drawFooter(img *image.RGBA) {
	footerHeight := r.px(baseFooterHeight)
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	footerTop := height - footerHeight
	overlayRect(img, image.Rect(0, footerTop, width, height), color.NRGBA{246, 242, 235, 224})
	overlayRect(img, image.Rect(0, footerTop, width, footerTop+r.px(1)), color.NRGBA{57, 69, 73, 20})

	plusX := r.px(baseScreenPadding) + r.px(23)
	iconCenterY := footerTop + r.px(54)
	overlayRoundedRect(
		img,
		image.Rect(plusX-r.px(23), iconCenterY-r.px(23), plusX+r.px(23), iconCenterY+r.px(23)),
		r.px(23),
		color.NRGBA{255, 255, 255, 230},
	)
	drawText(img, r.fonts.header, "+", plusX-r.px(7), iconCenterY+r.px(8), color.RGBA{96, 112, 120, 255})

	inputRect := image.Rect(
		r.px(baseScreenPadding)+r.px(56),
		footerTop+r.px(18),
		width-r.px(102),
		height-r.px(24),
	)
	overlayRoundedRect(img, inputRect, r.px(30), color.NRGBA{255, 255, 255, 240})
	drawText(img, r.fonts.input, r.spec.UI.ComposerPlaceholder, inputRect.Min.X+r.px(26), inputRect.Min.Y+r.px(42), color.RGBA{104, 117, 124, 255})
	r.drawPaperclipIcon(img, inputRect.Max.X-r.px(62), iconCenterY, color.RGBA{96, 112, 120, 255})
	r.drawCameraIcon(img, inputRect.Max.X-r.px(28), iconCenterY-r.px(3), color.RGBA{96, 112, 120, 255})

	micX := width - r.px(54)
	micY := footerTop + r.px(54)
	drawCircle(img, micX, micY, r.px(27), color.RGBA{13, 143, 114, 255})
	r.drawMicIcon(img, micX, micY-r.px(2), color.White)
}

func (r *Renderer) drawConversation(img *image.RGBA, state frameState) {
	maxBubbleWidth := int(float64(img.Bounds().Dx()) * 0.8)

	var layouts []bubbleLayout
	for i := 0; i < state.visibleMessages; i++ {
		layouts = append(layouts, r.layoutMessage(r.spec.Messages[i], maxBubbleWidth))
	}
	if state.typingIndex >= 0 {
		layouts = append(layouts, r.layoutTyping(r.spec.Messages[state.typingIndex], maxBubbleWidth))
	}

	totalHeight := 0
	for _, layout := range layouts {
		totalHeight += layout.height + r.px(baseMessageGap)
	}
	if totalHeight > 0 {
		totalHeight -= r.px(baseMessageGap)
	}

	availableHeight := r.bodyBottom - r.bodyTop
	scroll := 0
	if totalHeight > availableHeight {
		scroll = totalHeight - availableHeight
	}

	y := r.bodyTop - scroll
	for idx, layout := range layouts {
		x := r.px(baseScreenPadding)
		if layout.participant.Side == "right" {
			x = img.Bounds().Dx() - r.px(baseScreenPadding) - layout.width
		}
		rect := image.Rect(x, y, x+layout.width, y+layout.height)
		r.drawBubble(img, rect, layout, state, idx == len(layouts)-1 && state.typingIndex >= 0)
		y += layout.height + r.px(baseMessageGap)
	}
}

func (r *Renderer) layoutMessage(message chat.Message, maxBubbleWidth int) bubbleLayout {
	participant := r.spec.ParticipantByID(message.Sender)
	paddingX := r.px(baseBubblePaddingX)
	maxTextWidth := maxBubbleWidth - paddingX*2
	lines, width := wrapText(r.fonts.body, message.Text, maxTextWidth)
	timeWidth := textWidth(r.fonts.time, message.Timestamp)
	metaWidth := timeWidth
	if participant.Side == "right" {
		metaWidth += r.px(18)
	}
	if width < metaWidth+r.px(12) {
		width = metaWidth + r.px(12)
	}
	showSenderName := r.shouldShowSenderName(participant)
	if showSenderName {
		width = max(width, textWidth(r.fonts.name, participant.DisplayName))
	}

	textHeight := len(lines) * lineHeight(r.fonts.body)
	height := r.px(baseBubblePaddingTop+baseBubblePaddingBottom) + textHeight + r.px(12)
	if showSenderName {
		height += r.px(18)
	}
	return bubbleLayout{
		message:     message,
		participant: participant,
		lines:       lines,
		textWidth:   width,
		width:       width + paddingX*2,
		height:      height,
	}
}

func (r *Renderer) layoutTyping(message chat.Message, maxBubbleWidth int) bubbleLayout {
	participant := r.spec.ParticipantByID(message.Sender)
	width := max(110, textWidth(r.fonts.name, participant.DisplayName))
	paddingX := r.px(baseBubblePaddingX)
	if width > maxBubbleWidth-paddingX*2 {
		width = maxBubbleWidth - paddingX*2
	}
	height := r.px(56)
	return bubbleLayout{
		message: chat.Message{
			Sender: message.Sender,
		},
		participant: participant,
		textWidth:   width,
		width:       width + paddingX*2,
		height:      height,
	}
}

func (r *Renderer) drawBubble(img *image.RGBA, rect image.Rectangle, layout bubbleLayout, state frameState, isTyping bool) {
	leftBubble := parseHexColor("#fffaf4", color.RGBA{255, 250, 244, 255})
	rightBubble := parseHexColor("#d7f6de", color.RGBA{215, 246, 222, 255})
	bubbleColor := leftBubble
	if layout.participant.Side == "right" {
		bubbleColor = rightBubble
	}

	shadowRect := rect.Add(image.Pt(0, r.px(4)))
	overlayRoundedRect(img, shadowRect, r.px(18), color.NRGBA{41, 54, 58, 18})
	fillRoundedRect(img, rect, r.px(18), bubbleColor)
	drawRoundedRectOutline(img, rect, r.px(18), color.NRGBA{58, 69, 73, 18})
	drawBubbleTail(img, rect, layout.participant.Side, bubbleColor)

	showSenderName := r.shouldShowSenderName(layout.participant)
	paddingX := r.px(baseBubblePaddingX)
	if showSenderName {
		drawText(img, r.fonts.name, layout.participant.DisplayName, rect.Min.X+paddingX, rect.Min.Y+r.px(24), color.RGBA{13, 143, 114, 255})
	}

	contentTop := rect.Min.Y + r.px(baseBubblePaddingTop)
	if showSenderName {
		contentTop += r.px(18)
	}

	if isTyping {
		r.drawTypingDots(img, rect, state.typingPulse)
		return
	}

	for i, line := range layout.lines {
		y := contentTop + i*lineHeight(r.fonts.body)
		drawText(img, r.fonts.body, line, rect.Min.X+paddingX, y+r.px(15), color.RGBA{24, 34, 39, 255})
	}
	timeX := rect.Max.X - paddingX - textWidth(r.fonts.time, layout.message.Timestamp)
	if layout.participant.Side == "right" {
		timeX -= r.px(18)
	}
	timeY := rect.Max.Y - r.px(10)
	drawText(img, r.fonts.time, layout.message.Timestamp, timeX, timeY, color.RGBA{104, 117, 124, 255})
	if layout.participant.Side == "right" {
		r.drawCheckMarks(img, rect.Max.X-paddingX+r.px(2), rect.Max.Y-r.px(14), color.RGBA{87, 191, 241, 255})
	}
}

func (r *Renderer) drawTypingDots(img *image.RGBA, rect image.Rectangle, pulse float64) {
	centerY := rect.Min.Y + rect.Dy()/2
	startX := rect.Min.X + r.px(baseBubblePaddingX) + r.px(6)
	for i := 0; i < 3; i++ {
		alpha := uint8(95 + 130*math.Abs(math.Sin((pulse+float64(i)*0.18)*math.Pi*2)))
		drawCircle(img, startX+i*r.px(20), centerY-r.px(2), r.px(4), color.RGBA{134, 150, 160, alpha})
	}
}

func (r *Renderer) drawWallpaperPattern(img *image.RGBA) {
	pattern := color.NRGBA{215, 206, 197, 88}
	step := r.px(138)
	row := 0
	for y := -r.px(24); y < img.Bounds().Dy()+r.px(40); y += step {
		xOffset := 0
		if row%2 == 1 {
			xOffset = step / 2
		}
		for x := -r.px(18) - xOffset; x < img.Bounds().Dx()+r.px(40); x += step {
			r.drawWallpaperTile(img, x, y, pattern)
		}
		row++
	}
}

func (r *Renderer) drawPhoneFrame(img *image.RGBA) {
	fillRect(img, img.Bounds(), color.RGBA{245, 239, 227, 255})

	shadowRect := r.shellRect.Add(image.Pt(0, r.px(20)))
	overlayRoundedRect(img, shadowRect, r.px(42), color.NRGBA{19, 35, 30, 28})
	overlayRoundedRect(img, r.shellRect, r.px(42), color.NRGBA{255, 255, 255, 245})
	overlayRoundedRect(
		img,
		image.Rect(r.shellRect.Min.X, r.shellRect.Min.Y, r.shellRect.Max.X, r.shellRect.Min.Y+r.shellRect.Dy()/2),
		r.px(42),
		color.NRGBA{255, 255, 255, 100},
	)

	fillRoundedRect(img, r.screenRect, r.px(36), color.RGBA{232, 223, 210, 255})
	drawRoundedRectOutline(img, r.screenRect, r.px(36), color.NRGBA{175, 162, 144, 90})
}

func (r *Renderer) shouldShowSenderName(participant chat.Participant) bool {
	return participant.Side == "left"
}

func (r *Renderer) drawWallpaperTile(img *image.RGBA, x, y int, clr color.Color) {
	drawCircleOutline(img, x+r.px(24), y+r.px(30), r.px(10), clr)
	drawArcStroke(img, x+r.px(72), y+r.px(28), r.px(13), 0.5, 2.55, clr)
	drawRoundedRectOutline(img, image.Rect(x+r.px(94), y+r.px(18), x+r.px(118), y+r.px(42)), r.px(5), clr)
	drawLine(img, x+r.px(36), y+r.px(92), x+r.px(78), y+r.px(106), clr)
	drawLine(img, x+r.px(28), y+r.px(112), x+r.px(52), y+r.px(124), clr)
	drawLine(img, x+r.px(92), y+r.px(84), x+r.px(112), y+r.px(104), clr)
	drawArcStroke(img, x+r.px(103), y+r.px(112), r.px(11), 2.8, 5.95, clr)
	drawCircle(img, x+r.px(60), y+r.px(64), r.px(2), clr)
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
	return (face.Metrics().Height + fixed.I(baseLineGap)).Ceil()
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

func (r *Renderer) drawStatusIndicators(img *image.RGBA, x, y int, clr color.Color) {
	for i := 0; i < 4; i++ {
		height := r.px(4 + i*3)
		fillRect(img, image.Rect(x+i*r.px(7), y+r.px(18)-height, x+i*r.px(7)+r.px(4), y+r.px(18)), clr)
	}
	drawCircleOutline(img, x+r.px(42), y+r.px(10), r.px(9), clr)
	fillRect(img, image.Rect(x+r.px(51), y+r.px(7), x+r.px(54), y+r.px(13)), clr)
}

func (r *Renderer) drawBackArrow(img *image.RGBA, x, y int, clr color.Color) {
	drawLine(img, x+r.px(18), y-r.px(16), x, y, clr)
	drawLine(img, x, y, x+r.px(18), y+r.px(16), clr)
	drawLine(img, x, y, x+r.px(30), y, clr)
}

func (r *Renderer) drawVideoIcon(img *image.RGBA, x, y int, clr color.Color) {
	left := x - r.px(16)
	right := x + r.px(4)
	top := y - r.px(9)
	bottom := y + r.px(9)
	drawRoundedRectOutline(img, image.Rect(left, top, right, bottom), r.px(4), clr)
	drawLine(img, right, y-r.px(5), x+r.px(15), y-r.px(10), clr)
	drawLine(img, right, y+r.px(5), x+r.px(15), y+r.px(10), clr)
	drawLine(img, x+r.px(15), y-r.px(10), x+r.px(15), y+r.px(10), clr)
}

func (r *Renderer) drawPhoneIcon(img *image.RGBA, x, y int, clr color.Color) {
	points := []image.Point{
		image.Pt(x-r.px(8), y-r.px(12)),
		image.Pt(x-r.px(14), y-r.px(6)),
		image.Pt(x-r.px(11), y+r.px(4)),
		image.Pt(x-r.px(4), y+r.px(11)),
		image.Pt(x+r.px(2), y+r.px(8)),
		image.Pt(x-r.px(3), y+r.px(2)),
		image.Pt(x+r.px(4), y-r.px(5)),
		image.Pt(x+r.px(10), y),
		image.Pt(x+r.px(13), y-r.px(6)),
		image.Pt(x+r.px(7), y-r.px(12)),
	}
	drawPolyline(img, points, clr, true)
}

func (r *Renderer) drawMenuDots(img *image.RGBA, x, y int, clr color.Color) {
	for i := 0; i < 3; i++ {
		drawCircle(img, x, y+i*r.px(10), r.px(2), clr)
	}
}

func (r *Renderer) drawActionChip(img *image.RGBA, x, y, radius int, clr color.Color) {
	overlayRoundedRect(img, image.Rect(x-radius, y-radius, x+radius, y+radius), radius, clr)
}

func (r *Renderer) drawSmileIcon(img *image.RGBA, x, y int, clr color.Color) {
	drawCircleOutline(img, x, y, r.px(11), clr)
	drawCircle(img, x-r.px(4), y-r.px(2), r.px(1), clr)
	drawCircle(img, x+r.px(4), y-r.px(2), r.px(1), clr)
	drawArcStroke(img, x, y+r.px(1), r.px(6), 0.55, 2.6, clr)
}

func (r *Renderer) drawPaperclipIcon(img *image.RGBA, x, y int, clr color.Color) {
	drawArcStroke(img, x-r.px(3), y-r.px(1), r.px(8), -0.55, 2.45, clr)
	drawArcStroke(img, x+r.px(1), y+r.px(1), r.px(8), 2.55, 5.6, clr)
	drawArcStroke(img, x+r.px(1), y+r.px(1), r.px(4), 2.55, 5.15, clr)
}

func (r *Renderer) drawCameraIcon(img *image.RGBA, x, y int, clr color.Color) {
	body := image.Rect(x-r.px(10), y-r.px(8), x+r.px(10), y+r.px(7))
	drawRoundedRectOutline(img, body, r.px(4), clr)
	drawLine(img, x-r.px(4), y-r.px(8), x-r.px(1), y-r.px(12), clr)
	drawLine(img, x-r.px(1), y-r.px(12), x+r.px(5), y-r.px(12), clr)
	drawLine(img, x+r.px(5), y-r.px(12), x+r.px(7), y-r.px(8), clr)
	drawCircleOutline(img, x, y-r.px(1), r.px(4), clr)
	drawCircle(img, x+r.px(6), y-r.px(4), r.px(1), clr)
}

func (r *Renderer) drawMicIcon(img *image.RGBA, x, y int, clr color.Color) {
	drawRoundedRectOutline(img, image.Rect(x-r.px(5), y-r.px(12), x+r.px(5), y+r.px(4)), r.px(5), clr)
	drawArcStroke(img, x, y+r.px(2), r.px(10), 0.2, 2.95, clr)
	drawLine(img, x, y+r.px(4), x, y+r.px(14), clr)
	drawLine(img, x-r.px(6), y+r.px(14), x+r.px(6), y+r.px(14), clr)
}

func (r *Renderer) drawCheckMarks(img *image.RGBA, x, y int, clr color.Color) {
	drawLine(img, x-r.px(10), y-r.px(1), x-r.px(6), y+r.px(3), clr)
	drawLine(img, x-r.px(6), y+r.px(3), x-r.px(1), y-r.px(5), clr)
	drawLine(img, x-r.px(15), y-r.px(1), x-r.px(11), y+r.px(3), clr)
	drawLine(img, x-r.px(11), y+r.px(3), x-r.px(6), y-r.px(5), clr)
}

func drawArcStroke(img *image.RGBA, centerX, centerY, radius int, start, end float64, clr color.Color) {
	steps := max(12, radius*3)
	prevX := centerX + int(math.Cos(start)*float64(radius))
	prevY := centerY + int(math.Sin(start)*float64(radius))
	for i := 1; i <= steps; i++ {
		t := start + (end-start)*float64(i)/float64(steps)
		x := centerX + int(math.Cos(t)*float64(radius))
		y := centerY + int(math.Sin(t)*float64(radius))
		drawLine(img, prevX, prevY, x, y, clr)
		prevX, prevY = x, y
	}
}

func drawPolyline(img *image.RGBA, points []image.Point, clr color.Color, closed bool) {
	if len(points) < 2 {
		return
	}
	for i := 1; i < len(points); i++ {
		drawLine(img, points[i-1].X, points[i-1].Y, points[i].X, points[i].Y, clr)
	}
	if closed {
		drawLine(img, points[len(points)-1].X, points[len(points)-1].Y, points[0].X, points[0].Y, clr)
	}
}

func drawRoundedRectOutline(img *image.RGBA, rect image.Rectangle, radius int, clr color.Color) {
	left := rect.Min.X
	right := rect.Max.X
	top := rect.Min.Y
	bottom := rect.Max.Y

	drawLine(img, left+radius, top, right-radius, top, clr)
	drawLine(img, left+radius, bottom, right-radius, bottom, clr)
	drawLine(img, left, top+radius, left, bottom-radius, clr)
	drawLine(img, right, top+radius, right, bottom-radius, clr)

	drawArcStroke(img, left+radius, top+radius, radius, math.Pi, 1.5*math.Pi, clr)
	drawArcStroke(img, right-radius, top+radius, radius, 1.5*math.Pi, 2*math.Pi, clr)
	drawArcStroke(img, right-radius, bottom-radius, radius, 0, 0.5*math.Pi, clr)
	drawArcStroke(img, left+radius, bottom-radius, radius, 0.5*math.Pi, math.Pi, clr)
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
		for y := 0; y < 11; y++ {
			for x := 0; x < max(1, 7-y/2); x++ {
				px := rect.Max.X - 1 + x
				py := rect.Min.Y + 7 + y
				if image.Pt(px, py).In(img.Bounds()) {
					img.Set(px, py, clr)
				}
			}
		}
		return
	}

	for y := 0; y < 11; y++ {
		for x := 0; x < max(1, 7-y/2); x++ {
			px := rect.Min.X - x
			py := rect.Min.Y + 7 + y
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
