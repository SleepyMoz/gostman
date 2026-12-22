package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kunalgoesbyken/gostman/engine"
	"github.com/kunalgoesbyken/gostman/runner"
)

type Config struct {
	Root           string
	Source         string
	Stored         runner.Collection
	Policy         engine.Policy
	Environment    string
	Variables      map[string]string
	AllowProtected bool
	Editable       bool
	TrustGit       bool
	NoMouse        bool
	Theme          string
	Notice         string
}

func Run(config Config) error {
	model, err := newApp(config)
	if err != nil {
		return err
	}
	options := []tea.ProgramOption{tea.WithAltScreen()}
	if !config.NoMouse {
		options = append(options, tea.WithMouseCellMotion())
	}
	_, err = tea.NewProgram(model, options...).Run()
	return err
}
