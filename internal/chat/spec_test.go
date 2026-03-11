package chat

import "testing"

func TestNormalizeDefaults(t *testing.T) {
	spec := Spec{
		Participants: []Participant{
			{ID: "alex", DisplayName: "Alex", Side: "left"},
			{ID: "sam", DisplayName: "Sam", Side: "right"},
		},
		Messages: []Message{
			{Sender: "alex", Text: "hello"},
		},
	}

	if err := spec.Normalize(); err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}

	if spec.Video.Width != defaultWidth || spec.Video.Height != defaultHeight {
		t.Fatalf("expected default dimensions, got %dx%d", spec.Video.Width, spec.Video.Height)
	}
	if spec.Messages[0].Timestamp != "Now" {
		t.Fatalf("expected default timestamp, got %q", spec.Messages[0].Timestamp)
	}
	if spec.UI.ComposerPlaceholder != defaultComposerPlaceholder {
		t.Fatalf("expected default placeholder, got %q", spec.UI.ComposerPlaceholder)
	}
}

func TestApplyOverrides(t *testing.T) {
	spec := Spec{
		Participants: []Participant{
			{ID: "alex", DisplayName: "Alex", Side: "left"},
			{ID: "sam", DisplayName: "Sam", Side: "right"},
		},
		Messages: []Message{
			{Sender: "alex", Text: "hello"},
		},
	}
	if err := spec.Normalize(); err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}

	err := spec.ApplyOverrides(Overrides{
		TypingMS:        1200,
		BackgroundImage: "bg.png",
		AudioPath:       "bed.m4a",
		AudioVolume:     0.4,
		Avatars:         map[string]string{"alex": "alex.png"},
	})
	if err != nil {
		t.Fatalf("ApplyOverrides returned error: %v", err)
	}

	if spec.Video.TypingMS != 1200 {
		t.Fatalf("expected typing override, got %d", spec.Video.TypingMS)
	}
	if spec.Background.Image != "bg.png" || spec.Audio.Path != "bed.m4a" {
		t.Fatalf("expected media overrides to apply")
	}
	if spec.Participants[0].AvatarImage != "alex.png" {
		t.Fatalf("expected avatar override, got %q", spec.Participants[0].AvatarImage)
	}
}
