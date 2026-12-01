package server

import (
	"strings"
	"testing"
	"time"

	"github.com/Sublime12/local_code_review/git"
)

func TestCommentStoreAndPromptGeneration(t *testing.T) {
	store := NewCommentStore()

	comment := Comment{
		FilePath: "file_path/a/b/c.js",
		Line:     89,
		Text:     "you should do this per example instead of doing this",
		Snippet: []git.CodeLine{
			{LineNumber: 87, Content: "content 87"},
			{LineNumber: 88, Content: "content 88"},
			{LineNumber: 89, Content: "content 89", IsTarget: true},
			{LineNumber: 90, Content: "content 90"},
			{LineNumber: 91, Content: "content 91"},
		},
	}

	store.AddOrUpdate(&comment)

	list := store.List()
	if len(list) != 1 {
		t.Fatalf("Expected 1 comment, got %d", len(list))
	}

	prompt := store.GeneratePrompt()

	expectedFragments := []string{
		"review: you should do this per example instead of doing this",
		"file_path/a/b/c.js:89",
		"87 content 87",
		"88 content 88",
		"89 content 89",
		"90 content 90",
		"91 content 91",
	}

	for _, frag := range expectedFragments {
		if !strings.Contains(prompt, frag) {
			t.Errorf("Prompt missing expected fragment: %q\nPrompt output:\n%s", frag, prompt)
		}
	}
}

func TestCommentStoreGeneralAndFileComments(t *testing.T) {
	store := NewCommentStore()

	store.AddOrUpdate(&Comment{
		FilePath: "",
		Line:     0,
		Text:     "Split server package into handlers and domain store",
	})
	store.AddOrUpdate(&Comment{
		FilePath: "server/server.go",
		Line:     0,
		Text:     "Extract routing middleware here",
	})

	prompt := store.GeneratePrompt()

	expectedFragments := []string{
		"review (general): Split server package into handlers and domain store",
		"review: Extract routing middleware here\nserver/server.go",
	}
	for _, frag := range expectedFragments {
		if !strings.Contains(prompt, frag) {
			t.Errorf("Prompt missing expected fragment: %q\nPrompt output:\n%s", frag, prompt)
		}
	}
	if strings.Contains(prompt, ":0") {
		t.Errorf("Prompt should not include :0 for general or file-level comments:\n%s", prompt)
	}
}

func TestCommentStoreUpdatePreservesMetadata(t *testing.T) {
	store := NewCommentStore()
	origTime := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

	c := Comment{
		ID:        "file.go:10:1",
		FilePath:  "file.go",
		Line:      10,
		Text:      "Original note",
		Snippet:   []git.CodeLine{{LineNumber: 10, Content: "return err", IsTarget: true}},
		CreatedAt: origTime,
	}
	store.AddOrUpdate(&c)

	edited := Comment{
		ID:       "file.go:10:1",
		FilePath: "file.go",
		Line:     10,
		Text:     "Edited note",
	}
	store.AddOrUpdate(&edited)

	if !edited.CreatedAt.Equal(origTime) {
		t.Errorf("Expected CreatedAt %v to be preserved, got %v", origTime, edited.CreatedAt)
	}
	if len(edited.Snippet) != 1 || edited.Snippet[0].Content != "return err" {
		t.Errorf("Expected snippet to be preserved, got %+v", edited.Snippet)
	}

	prompt := store.GeneratePrompt()
	if !strings.Contains(prompt, "review: Edited note") || strings.Contains(prompt, "Original note") {
		t.Errorf("Expected prompt to reflect edited note:\n%s", prompt)
	}
}
