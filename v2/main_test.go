package main

import (
	"strings"
	"testing"

	"github.com/ebisuG/git-review-commit-v2/internal/config"
	"github.com/ebisuG/git-review-commit-v2/internal/prompt"
	"github.com/ebisuG/git-review-commit-v2/internal/review"
)

var gitStyleInput1 = strings.Split(`git-review -m "test-title" -m "test-body"`, " ")
var gitStyleInput2 = strings.Split(`git-review -m "test-title"`, " ")

func TestMain(t *testing.T) {
	app := NewMockApp(gitStyleInput1)
	isSuccessed := app.Run()
	if isSuccessed != nil {
		t.Errorf("App failed running")
	}
}

func TestMain2(t *testing.T) {
	app := NewMockApp(gitStyleInput2)
	isSuccessed := app.Run()
	if isSuccessed != nil {
		t.Errorf("App failed running")
	}
}

func NewMockApp(input []string) *App {
	loader := NewStubLoader()
	return &App{
		reviewer:    NewStubReviewer(),
		interpreter: NewInterpreter(),
		validater:   NewValidater(),
		input:       input,
		loader:      loader,
		prompter:    prompt.NewPrompter(),
	}
}

type StubReviewer struct{}

func (c *StubReviewer) Review(question string) (string, error) {
	return "Called StubReviewer.Review", nil
}

var _ review.Reviewer = (*StubReviewer)(nil)

func NewStubReviewer() *StubReviewer {
	return &StubReviewer{}
}

type StubLoader struct{}

func (s *StubLoader) Load() (*config.Config, error) {
	return &config.Config{
		ApiKey:           "dummy-api-key",
		ProviderAndModel: "dummy-provider/dummy-model",
		ReviewStyle:      "point out good part",
	}, nil
}

var _ config.Loader = (*StubLoader)(nil)

func NewStubLoader() *StubLoader {
	return &StubLoader{}
}
