package internal

import (
	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
)

type model struct {
	width  int
	height int

	tabs        []string
	tabContents []string
	activeTab   int

	styles  *styles
	spinner spinner.Model

	quitting bool
	err      error
}

func InitialModel(width int, height int) model {
	s := spinner.New()
	s.Spinner = spinner.Moon
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	tabs := []string{"Weather 󰖔", "RSS ", "GitHub "}
	tabContents := []string{"Loading curl wttr.in...", "Loading hackernews and local news...", "Loading github most active users.."}

	return model{
		width:       width,
		height:      height,
		tabs:        tabs,
		tabContents: tabContents,
		styles:      initialStyles(),
		spinner:     s,
	}
}
