package render

import (
	"testing"

	"github.com/shyamzzp/chatgeni/internal/chat"
)

func TestComputePhoneLayoutFitsWithinCanvas(t *testing.T) {
	shellRect, screenRect, chatRect := computePhoneLayout(1080, 1920)

	if shellRect.Min.X < 0 || shellRect.Min.Y < 0 {
		t.Fatalf("shell rect starts outside canvas: %#v", shellRect)
	}
	if shellRect.Max.X > 1080 || shellRect.Max.Y > 1920 {
		t.Fatalf("shell rect exceeds canvas: %#v", shellRect)
	}
	if !screenRect.In(shellRect) {
		t.Fatalf("screen rect %#v should be contained by shell rect %#v", screenRect, shellRect)
	}
	if !chatRect.In(screenRect) {
		t.Fatalf("chat rect %#v should be contained by screen rect %#v", chatRect, screenRect)
	}
}

func TestShouldShowSenderNameMatchesPreviewBehavior(t *testing.T) {
	spec := &chat.Spec{
		ChatTitle: "Test",
		Participants: []chat.Participant{
			{ID: "ava", DisplayName: "Ava", Side: "left"},
			{ID: "noah", DisplayName: "Noah", Side: "right"},
		},
		Messages: []chat.Message{
			{Sender: "ava", Text: "Hi", Timestamp: "9:41 AM"},
		},
		Video: chat.Video{Width: 1080, Height: 1920, FPS: 30},
	}

	if err := spec.Normalize(); err != nil {
		t.Fatalf("normalize spec: %v", err)
	}

	renderer, err := New(spec)
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}

	if !renderer.shouldShowSenderName(spec.Participants[0]) {
		t.Fatal("expected left-side participant name to be shown")
	}
	if renderer.shouldShowSenderName(spec.Participants[1]) {
		t.Fatal("expected right-side participant name to be hidden")
	}
}
