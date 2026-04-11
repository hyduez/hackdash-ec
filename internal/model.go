package internal

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
)

const (
	TabWeather int = iota
	TabRSS
	TabGitHub
)

type model struct {
	width  int
	height int

	tabs        []string
	tabContents []string
	activeTab   int

	styles  *styles
	spinner spinner.Model

	weatherContent string
	weatherLoaded  bool
	weatherErr     error

	rssList   list.Model
	rssLoaded bool
	rssErr    error

	githubTable  table.Model
	githubLoaded bool
	githubErr    error

	quitting bool
	err      error
}

func InitialModel(width int, height int) model {
	s := spinner.New()
	s.Spinner = spinner.Meter
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("205")).Bold(true)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("240"))

	rssList := list.New([]list.Item{}, delegate, width, 0)
	rssList.SetShowStatusBar(false)
	rssList.SetFilteringEnabled(false)
	rssList.SetShowHelp(true)

	columns := []table.Column{
		{Title: "Rank", Width: 6},
		{Title: "Username", Width: 30},
	}

	githubTable := table.New(
		table.WithColumns(columns),
		table.WithRows([]table.Row{}),
		table.WithFocused(true),
		table.WithHeight(15),
	)

	syndicate := table.DefaultStyles()
	syndicate.Header = syndicate.Header.
		Bold(true).
		Foreground(lipgloss.Color("205")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true)

	syndicate.Selected = syndicate.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57"))

	githubTable.SetStyles(syndicate)

	return model{
		width:  width,
		height: height,

		tabs: []string{"Weather 󰖔", "RSS ", "GitHub "},

		styles:  initialStyles(),
		spinner: s,

		rssList:     rssList,
		githubTable: githubTable,

		rssLoaded:     false,
		weatherLoaded: false,
		githubLoaded:  false,
	}
}
