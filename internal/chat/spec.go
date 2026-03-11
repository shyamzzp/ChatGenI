package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	defaultWidth         = 1080
	defaultHeight        = 1920
	defaultFPS           = 30
	defaultTypingMS      = 900
	defaultMessageHoldMS = 1600
	defaultEndingHoldMS  = 2200
)

type Spec struct {
	ChatTitle    string        `json:"chat_title"`
	Theme        string        `json:"theme"`
	Participants []Participant `json:"participants"`
	Messages     []Message     `json:"messages"`
	Video        Video         `json:"video"`
}

type Participant struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Side        string `json:"side"`
	AvatarColor string `json:"avatar_color"`
}

type Message struct {
	Sender    string `json:"sender"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}

type Video struct {
	Width         int `json:"width"`
	Height        int `json:"height"`
	FPS           int `json:"fps"`
	TypingMS      int `json:"typing_ms"`
	MessageHoldMS int `json:"message_hold_ms"`
	EndingHoldMS  int `json:"ending_hold_ms"`
}

func LoadFromFile(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var spec Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}

	if err := spec.normalize(); err != nil {
		return nil, err
	}

	return &spec, nil
}

func (s *Spec) normalize() error {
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

	if s.Video.Width < 720 || s.Video.Height < 1280 {
		return errors.New("video size must be at least 720x1280 for a clear portrait export")
	}
	if s.Video.FPS < 24 || s.Video.FPS > 60 {
		return errors.New("fps must be between 24 and 60")
	}

	participants := make(map[string]*Participant, len(s.Participants))
	var leftCount, rightCount int
	for i := range s.Participants {
		p := &s.Participants[i]
		p.ID = strings.TrimSpace(p.ID)
		p.DisplayName = strings.TrimSpace(p.DisplayName)
		p.Side = strings.ToLower(strings.TrimSpace(p.Side))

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
