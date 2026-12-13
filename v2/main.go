package main

import (
	"fmt"
	"os"

	"github.com/ebisuG/git-review-commit-v2/internal/cli"
	"github.com/ebisuG/git-review-commit-v2/internal/config"
	"github.com/ebisuG/git-review-commit-v2/internal/llm"
	"github.com/ebisuG/git-review-commit-v2/internal/prompt"
	"github.com/ebisuG/git-review-commit-v2/internal/review"
)

func NewReviewer(conf config.Loader) (review.Reviewer, error) {
	reviewer, err := llm.NewAnyLlmGoReviewer(conf)
	if err != nil {
		return nil, fmt.Errorf("get reviewer : %w", err)
	}
	return reviewer, nil
}

func NewLoader() config.Loader {
	loader := config.NewYamlLoader("config.yaml", "review-style.txt")
	return loader
}

func NewInterpreter() cli.Interpreter {
	interpreter := cli.NewGitReviewInterpreter()
	return &interpreter
}

func NewValidater() cli.Validater {
	validater := cli.NewGitReviewValidater()
	return &validater
}

type App struct {
	reviewer    review.Reviewer
	interpreter cli.Interpreter
	validater   cli.Validater
	input       []string
	loader      config.Loader
	prompter    prompt.Prompter
}

type Runner interface {
	Run() error
}

func (a *App) Run() error {
	err := a.validater.Validate(a.input)
	if err != nil {
		return fmt.Errorf("invalid cli format: %w", err)
	}

	command, err := a.interpreter.Interpret(a.input)
	if err != nil {
		return fmt.Errorf("interpret input: %w", err)
	}

	prompt, err := a.prompter.Prompt(command, a.loader)
	if err != nil {
		return fmt.Errorf("build prompt: %w", err)
	}

	result, err := a.reviewer.Review(prompt)
	if err != nil {
		return fmt.Errorf("review: %w", err)
	}
	fmt.Println(result)
	return nil
}

func NewApp() (*App, error) {
	loader := NewLoader()

	reviewer, err := NewReviewer(loader)
	if err != nil {
		return nil, fmt.Errorf("load reviewer config: %w", err)
	}

	return &App{
		reviewer:    reviewer,
		interpreter: NewInterpreter(),
		validater:   NewValidater(),
		input:       cli.GetArgs(),
		loader:      loader,
		prompter:    prompt.NewPrompter(),
	}, nil
}

var _ Runner = (*App)(nil)

func run() error {
	app, err := NewApp()
	if err != nil {
		return fmt.Errorf("start app : %w", err)
	}
	return app.Run()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
