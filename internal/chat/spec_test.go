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

	if err := spec.normalize(); err != nil {
		t.Fatalf("normalize returned error: %v", err)
	}

	if spec.Video.Width != defaultWidth || spec.Video.Height != defaultHeight {
		t.Fatalf("expected default dimensions, got %dx%d", spec.Video.Width, spec.Video.Height)
	}
	if spec.Messages[0].Timestamp != "Now" {
		t.Fatalf("expected default timestamp, got %q", spec.Messages[0].Timestamp)
	}
}
