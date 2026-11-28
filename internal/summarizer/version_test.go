package summarizer

import "testing"

func TestPromptVersionTracksPromptAndQuoting(t *testing.T) {
	if PromptVersion != versionOf(systemPrompt, userMessage) || len(PromptVersion) != 12 {
		t.Fatal("unexpected prompt version", PromptVersion)
	}
	if versionOf(systemPrompt+" ", userMessage) == PromptVersion {
		t.Fatal("system prompt edit kept the version")
	}
	if versionOf(systemPrompt, func(s string) string { return "<data>" + userMessage(s) + "</data>" }) == PromptVersion {
		t.Fatal("quoting change kept the version")
	}
}
