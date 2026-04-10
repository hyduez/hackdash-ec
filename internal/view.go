package internal

import (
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

	content := m.styles.window.
		Width(m.width).
		Height(contentHeight).
		UnsetBorderTop().
		Render(m.tabContents[m.activeTab])

	fullUI := lipgloss.JoinVertical(lipgloss.Top, tabBar, content)

	v := tea.NewView(fullUI)
	v.AltScreen = true
	return v
}
