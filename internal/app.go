package internal

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/gologme/log"
	"github.com/hyduez/hackdash-ec/internal/utils"
)

var quitKeys = key.NewBinding(
	key.WithKeys("q", "ctrl+c"),
	key.WithHelp("", "press q to quit"),
)

func (m model) Init() tea.Cmd {
	return tea.Batch(utils.FetchWeather(), utils.FetchRSS(), utils.FetchGitHubUsers(), m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if key.Matches(msg, quitKeys) {
			m.quitting = true
			return m, tea.Quit
		}

		if m.activeTab == TabRSS {
			m.rssList, cmd = m.rssList.Update(msg)
		}

		if m.activeTab == TabGitHub && m.githubLoaded && m.githubErr == nil {
			m.githubTable, cmd = m.githubTable.Update(msg)
		}

		switch msg.String() {
		case "right", "tab":
			m.activeTab = min(m.activeTab+1, len(m.tabs)-1)
		case "left", "shift+tab":
			m.activeTab = max(m.activeTab-1, 0)
		}
		return m, cmd

	case utils.WeatherMsg:
		m.weatherContent = string(msg)
		m.weatherLoaded = true
		return m, nil

	case utils.GitHubUsersMsg:
		m.githubLoaded = true
		m.githubErr = nil

		rows := make([]table.Row, len(msg.Users))
		for i, user := range msg.Users {
			rows[i] = table.Row{
				fmt.Sprintf("%dth", i+1),
				fmt.Sprintf("github.com/%s", user),
			}
		}
		m.githubTable.SetRows(rows)
		return m, nil

	case utils.GitHubErrMsg:
		m.githubErr = msg.Err
		m.githubLoaded = true
		return m, nil

	case utils.RSSLoadedMsg:
		m.rssLoaded = true
		m.rssErr = nil

		listItems := make([]list.Item, len(msg.Items))
		for i, item := range msg.Items {
			listItems[i] = item
		}

		m.rssList.SetItems(listItems)
		return m, nil

	case utils.RSSErrMsg:
		m.rssLoaded = true
		m.rssErr = msg.Err
		return m, nil
	}

	if !m.rssLoaded || !m.githubLoaded || !m.weatherLoaded {
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func App() {
	m := InitialModel(0, 0)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		log.Error(err)
		os.Exit(1)
	}
}
