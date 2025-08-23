package pages

import (
	tea "github.com/charmbracelet/bubbletea"
)


type homeModel struct {
	attrs pageAttributes
}

func (m homeModel) pageInit(attrs pageAttributes) tea.Model {
	return homeModel{
		attrs: attrs,
	}
}

func (m homeModel) Init() tea.Cmd {
	return nil
}

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "g":
			return rootModel{}.switchScreen(gameModel{}, m.attrs)
		}
	}
	return m, nil
}

func (m homeModel) View() string {
	return "Shall we play a game?"
}
