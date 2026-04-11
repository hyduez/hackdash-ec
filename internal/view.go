package internal

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	if m.width == 0 || m.height == 0 || m.styles == nil {
		return tea.NewView("Hold a second!")
	}

	var renderedTabs []string
	for i, t := range m.tabs {
		if i == m.activeTab {
			renderedTabs = append(renderedTabs, m.styles.activeTab.Render(t))
		} else {
			renderedTabs = append(renderedTabs, m.styles.inactiveTab.Render(t))
		}
	}

	tabsRow := lipgloss.JoinHorizontal(lipgloss.Left, renderedTabs...)

	var underlineParts []string

	for i := range m.tabs {
		w := lipgloss.Width(renderedTabs[i])
		underlineParts = append(underlineParts, strings.Repeat("─", w))
	}

	underlineRow := lipgloss.JoinHorizontal(lipgloss.Left, underlineParts...)
	underlineRow = m.styles.tabFiller.Render(underlineRow)

	remainingWidth := m.width - lipgloss.Width(tabsRow)
	if remainingWidth > 0 {
		tabsRow += strings.Repeat(" ", remainingWidth)
		underlineRow += m.styles.tabFiller.Render(strings.Repeat("─", remainingWidth))
	}

	tabBar := lipgloss.JoinVertical(lipgloss.Top, tabsRow, underlineRow)

	contentHeight := max(1, m.height-lipgloss.Height(tabBar))

	var content string
	switch m.activeTab {
	case TabWeather:
		if !m.weatherLoaded {
			content = fmt.Sprintf("%s Loading curl wttr.in...", m.spinner.View())
		} else if m.weatherErr != nil {
			content = "Error loading Weather:\n" + m.weatherErr.Error()
		} else {
			content = m.weatherContent
		}

	case TabRSS:
		if !m.rssLoaded {
			content = fmt.Sprintf("%s Loading RSS feeds...", m.spinner.View())
		} else if m.rssErr != nil {
			content = "Error loading RSS:\n" + m.rssErr.Error()
		} else {
			listHeight := max(1, contentHeight-3)
			m.rssList.SetSize(m.width-4, listHeight)
			content = m.rssList.View()
		}

	case TabGitHub:
		if !m.githubLoaded {
			content = fmt.Sprintf("%s Loading GitHub Top Users...", m.spinner.View())
		} else if m.githubErr != nil {
			content = "Error: " + m.githubErr.Error()
		} else {
			tableHeight := max(5, contentHeight-2)
			m.githubTable.SetHeight(tableHeight)
			m.githubTable.SetWidth(m.width - 4)

			content = m.githubTable.View()
		}
	}

	contentBlock := m.styles.window.
		Width(m.width).
		Height(contentHeight).
		UnsetBorderTop().
		Render(content)

	fullUI := lipgloss.JoinVertical(lipgloss.Top, tabBar, contentBlock)

	v := tea.NewView(fullUI)
	v.AltScreen = true
	return v
}
