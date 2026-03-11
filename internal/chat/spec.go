package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultWidth               = 1080
	defaultHeight              = 1920
	defaultFPS                 = 30
	defaultTypingMS            = 900
	defaultMessageHoldMS       = 1600
	defaultEndingHoldMS        = 2200
	defaultBackgroundColor     = "#efe8df"
	defaultBackgroundOverlay   = 0.18
	defaultAudioVolume         = 0.85
	defaultComposerPlaceholder = "Message"
)

type Spec struct {
	ChatTitle    string        `json:"chat_title"`
	Theme        string        `json:"theme"`
	Participants []Participant `json:"participants"`
	Messages     []Message     `json:"messages"`
	Video        Video         `json:"video"`
	Background   Background    `json:"background"`
	Audio        Audio         `json:"audio"`
	UI           UI            `json:"ui"`
}

type Participant struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Side        string `json:"side"`
	AvatarColor string `json:"avatar_color"`
	AvatarImage string `json:"avatar_image"`
}

type Message struct {
	Sender        string `json:"sender"`
	Text          string `json:"text"`
	Timestamp     string `json:"timestamp"`
	TypingMS      int    `json:"typing_ms"`
	HoldMS        int    `json:"hold_ms"`
	PauseBeforeMS int    `json:"pause_before_ms"`
	PauseAfterMS  int    `json:"pause_after_ms"`
	ShowTyping    *bool  `json:"show_typing"`
}

type Video struct {
	Width         int `json:"width"`
	Height        int `json:"height"`
	FPS           int `json:"fps"`
	TypingMS      int `json:"typing_ms"`
	MessageHoldMS int `json:"message_hold_ms"`
	EndingHoldMS  int `json:"ending_hold_ms"`
}

type Background struct {
	Color          string  `json:"color"`
	Image          string  `json:"image"`
	OverlayOpacity float64 `json:"overlay_opacity"`
}

type Audio struct {
	Path   string  `json:"path"`
	Volume float64 `json:"volume"`
	Loop   bool    `json:"loop"`
}

type UI struct {
	HeaderSubtitle      string `json:"header_subtitle"`
	ComposerPlaceholder string `json:"composer_placeholder"`
}

type Overrides struct {
	Width               int
	Height              int
	FPS                 int
	TypingMS            int
	MessageHoldMS       int
	EndingHoldMS        int
	BackgroundImage     string
	BackgroundColor     string
	BackgroundOverlay   float64
	AudioPath           string
	AudioVolume         float64
	AudioLoop           bool
	ComposerPlaceholder string
	HeaderSubtitle      string
	Avatars             map[string]string
}

func LoadFromFile(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return Parse(data, filepath.Dir(path))
}

func Parse(data []byte, baseDir string) (*Spec, error) {
	var spec Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	spec.resolveRelativePaths(baseDir)

	if err := spec.Normalize(); err != nil {
		return nil, err
	}

	return &spec, nil
}

func (s *Spec) ApplyOverrides(overrides Overrides) error {
	if overrides.Width > 0 {
		s.Video.Width = overrides.Width
	}
	if overrides.Height > 0 {
		s.Video.Height = overrides.Height
	}
	if overrides.FPS > 0 {
		s.Video.FPS = overrides.FPS
	}
	if overrides.TypingMS > 0 {
		s.Video.TypingMS = overrides.TypingMS
	}
	if overrides.MessageHoldMS > 0 {
		s.Video.MessageHoldMS = overrides.MessageHoldMS
	}
	if overrides.EndingHoldMS > 0 {
		s.Video.EndingHoldMS = overrides.EndingHoldMS
	}
	if overrides.BackgroundImage != "" {
		s.Background.Image = overrides.BackgroundImage
	}
	if overrides.BackgroundColor != "" {
		s.Background.Color = overrides.BackgroundColor
	}
	if overrides.BackgroundOverlay >= 0 {
		s.Background.OverlayOpacity = overrides.BackgroundOverlay
	}
	if overrides.AudioPath != "" {
		s.Audio.Path = overrides.AudioPath
	}
	if overrides.AudioVolume >= 0 {
		s.Audio.Volume = overrides.AudioVolume
	}
	if overrides.AudioLoop {
		s.Audio.Loop = true
	}
	if overrides.ComposerPlaceholder != "" {
		s.UI.ComposerPlaceholder = overrides.ComposerPlaceholder
	}
	if overrides.HeaderSubtitle != "" {
		s.UI.HeaderSubtitle = overrides.HeaderSubtitle
	}
	for id, avatarPath := range overrides.Avatars {
		found := false
		for i := range s.Participants {
			if s.Participants[i].ID == id {
				s.Participants[i].AvatarImage = avatarPath
				found = true
			}
		}
		if !found {
			return fmt.Errorf("avatar override references unknown participant %q", id)
		}
	}

	return s.Normalize()
}

func (s *Spec) Normalize() error {
	if s.ChatTitle == "" {
		s.ChatTitle = "WhatsApp Chat"
	}
	if s.Theme == "" {
		s.Theme = "whatsapp"
	}
	if strings.ToLower(s.Theme) != "whatsapp" {
		return fmt.Errorf("unsupported theme %q", s.Theme)
	}
	if len(s.Participants) < 2 {
		return errors.New("at least two participants are required")
	}
	if len(s.Messages) == 0 {
		return errors.New("at least one message is required")
	}

	if s.Video.Width == 0 {
		s.Video.Width = defaultWidth
	}
	if s.Video.Height == 0 {
		s.Video.Height = defaultHeight
	}
	if s.Video.FPS == 0 {
		s.Video.FPS = defaultFPS
	}
	if s.Video.TypingMS == 0 {
		s.Video.TypingMS = defaultTypingMS
	}
	if s.Video.MessageHoldMS == 0 {
		s.Video.MessageHoldMS = defaultMessageHoldMS
	}
	if s.Video.EndingHoldMS == 0 {
		s.Video.EndingHoldMS = defaultEndingHoldMS
	}

	if s.Background.Color == "" {
		s.Background.Color = defaultBackgroundColor
	}
	if s.Background.Image == "" && s.Background.OverlayOpacity == 0 {
		s.Background.OverlayOpacity = defaultBackgroundOverlay
	}
	if s.Audio.Path == "" && s.Audio.Volume == 0 {
		s.Audio.Volume = defaultAudioVolume
	}
	if s.UI.ComposerPlaceholder == "" {
		s.UI.ComposerPlaceholder = defaultComposerPlaceholder
	}

	if s.Video.Width < 720 || s.Video.Height < 1280 {
		return errors.New("video size must be at least 720x1280 for a clear portrait export")
	}
	if s.Video.FPS < 24 || s.Video.FPS > 60 {
		return errors.New("fps must be between 24 and 60")
	}
	if s.Background.OverlayOpacity < 0 || s.Background.OverlayOpacity > 1 {
		return errors.New("background overlay opacity must be between 0 and 1")
	}
	if s.Audio.Volume < 0 || s.Audio.Volume > 2 {
		return errors.New("audio volume must be between 0 and 2")
	}

	participants := make(map[string]*Participant, len(s.Participants))
	var leftCount, rightCount int
	for i := range s.Participants {
		p := &s.Participants[i]
		p.ID = strings.TrimSpace(p.ID)
		p.DisplayName = strings.TrimSpace(p.DisplayName)
		p.Side = strings.ToLower(strings.TrimSpace(p.Side))
		p.AvatarColor = strings.TrimSpace(p.AvatarColor)
		p.AvatarImage = strings.TrimSpace(p.AvatarImage)

		if p.ID == "" {
			return errors.New("participant id cannot be empty")
		}
		if p.DisplayName == "" {
			p.DisplayName = p.ID
		}
		if p.Side == "" {
			if i == 0 {
				p.Side = "left"
			} else {
				p.Side = "right"
			}
		}
		if p.Side != "left" && p.Side != "right" {
			return fmt.Errorf("participant %q has invalid side %q", p.ID, p.Side)
		}
		if p.Side == "left" {
			leftCount++
		} else {
			rightCount++
		}
		if _, exists := participants[p.ID]; exists {
			return fmt.Errorf("duplicate participant id %q", p.ID)
		}
		participants[p.ID] = p
	}
	if leftCount == 0 || rightCount == 0 {
		return errors.New("participants must include at least one left and one right speaker")
	}

	for i := range s.Messages {
		m := &s.Messages[i]
		m.Sender = strings.TrimSpace(m.Sender)
		m.Text = strings.TrimSpace(m.Text)
		m.Timestamp = strings.TrimSpace(m.Timestamp)

		if m.Sender == "" {
			return fmt.Errorf("message %d is missing sender", i)
		}
		if _, exists := participants[m.Sender]; !exists {
			return fmt.Errorf("message %d references unknown sender %q", i, m.Sender)
		}
		if m.Text == "" {
			return fmt.Errorf("message %d is empty", i)
		}
		if m.Timestamp == "" {
			m.Timestamp = "Now"
		}
		if m.TypingMS < 0 || m.HoldMS < 0 || m.PauseBeforeMS < 0 || m.PauseAfterMS < 0 {
			return fmt.Errorf("message %d timing values must be >= 0", i)
		}
	}

	return nil
}

func (s *Spec) ParticipantByID(id string) Participant {
	for _, participant := range s.Participants {
		if participant.ID == id {
			return participant
		}
	}
	return Participant{}
}

func (s *Spec) EffectiveTypingMS(m Message) int {
	if m.ShowTyping != nil && !*m.ShowTyping {
		return 0
	}
	if m.TypingMS > 0 {
		return m.TypingMS
	}
	return s.Video.TypingMS
}

func (s *Spec) EffectiveHoldMS(m Message) int {
	if m.HoldMS > 0 {
		return m.HoldMS
	}
	return s.Video.MessageHoldMS
}

func (s *Spec) resolveRelativePaths(baseDir string) {
	s.Background.Image = resolvePath(baseDir, s.Background.Image)
	s.Audio.Path = resolvePath(baseDir, s.Audio.Path)
	for i := range s.Participants {
		s.Participants[i].AvatarImage = resolvePath(baseDir, s.Participants[i].AvatarImage)
	}
}

func resolvePath(baseDir, path string) string {
	path = strings.TrimSpace(path)
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Clean(filepath.Join(baseDir, path))
}
