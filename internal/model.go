package internal

import (
	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
)

const (
	weatherView uint = iota
	rssView
	githubView
)

type model struct {
	state    uint
	spinner  spinner.Model
	quitting bool
	err      error
}

func InitialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Moon
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	return model{
		state:   weatherView,
		spinner: s,
	}
}
