package prompt

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/ebisuG/git-review-commit-v2/internal/cli"
	"github.com/ebisuG/git-review-commit-v2/internal/config"
)

type promptData struct {
	UserInput      userInput
	BasePrompt     string
	OutputTemplate string
	GitLog         string
	GitDiff        string
}

type userInput struct {
	UserDraft                string
	UserPreferredReviewStyle string
}

func gitDiff() (string, error) {
	diff, err := buildDiff()
	if err != nil {
		return "", fmt.Errorf("get git diff information : %w", err)
	}

	templater, err := template.New("diff").Parse(diffTemplate)
	if err != nil {
		return "", fmt.Errorf("read template to parse git diff information : %w", err)
	}
	var diffBuf bytes.Buffer
	err = templater.Execute(&diffBuf, diff)
	if err != nil {
		return "", fmt.Errorf("inject git diff result into template : %w", err)
	}

	return diffBuf.String(), nil
}

func userInputBuild(command cli.Command, loader config.Loader) (userInput, error) {
	const ct = cli.CommandTemplate
	tmpl, err := template.New("input").Parse(ct)
	if err != nil {
		return userInput{}, err
	}
	var inputBuf bytes.Buffer
	err = tmpl.Execute(&inputBuf, command)
	if err != nil {
		return userInput{}, err
	}
	s := inputBuf.String()

	conf, err := loader.Load()

	if err != nil {
		return userInput{}, err
	}

	var userInput userInput
	userInput.UserDraft = s
	userInput.UserPreferredReviewStyle = conf.ReviewStyle
	return userInput, nil
}

func convUserInputToPromptData(userInput userInput) (promptData, error) {
	gitLog, err := readGitLog()
	if err != nil {
		return promptData{}, err
	}
	gitDiff, err := gitDiff()
	if err != nil {
		fmt.Println("Cannot Get Git Diff")
		fmt.Println(err)
	}

	return promptData{UserInput: userInput, BasePrompt: basePrompt, OutputTemplate: outputTemplate, GitLog: gitLog, GitDiff: gitDiff}, nil
}

func convDataToPrompt(data promptData) (string, error) {
	prompt, err := template.New("prompt").Parse(prompTemplate)
	if err != nil {
		return "", err
	}
	var promptBuf bytes.Buffer
	err = prompt.Execute(&promptBuf, data)
	if err != nil {
		return "", err
	}
	t := promptBuf.String()
	return t, nil
}

func promptBuild(userInput userInput) (string, error) {
	promptData, err := convUserInputToPromptData(userInput)
	if err != nil {
		return "", fmt.Errorf("failed to get prompt data: %w", err)
	}
	prompt, err := convDataToPrompt(promptData)
	if err != nil {
		return "", fmt.Errorf("failed to get prompt message: %w", err)
	}
	return prompt, nil
}

type UserInputToPrompt struct{}

type Prompter interface {
	Prompt(command cli.Command, loader config.Loader) (string, error)
}

func (u *UserInputToPrompt) Prompt(command cli.Command, loader config.Loader) (string, error) {
	userInput, err := userInputBuild(command, loader)
	if err != nil {
		return "", fmt.Errorf("failed to build user's input:%w", err)
	}

	prompt, err := promptBuild(userInput)
	if err != nil {
		return "", fmt.Errorf("failed to build prompt:%w", err)
	}
	return prompt, nil
}

var _ Prompter = (*UserInputToPrompt)(nil)

func NewPrompter() Prompter {
	return &UserInputToPrompt{}
}
