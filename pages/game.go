package pages

import (
	tea "github.com/charmbracelet/bubbletea"
	// "github.com/charmbracelet/lipgloss"
	// "github.com/charmbracelet/ssh"
)


type gameModel struct {
	attrs pageAttributes
}

func (m gameModel) pageInit(attrs pageAttributes) tea.Model {
	return gameModel{
		attrs: attrs,
	}
}

func (m gameModel) Init() tea.Cmd {
	return nil
}

func (m gameModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m gameModel) View() string {
	return "The only winning move is not to play"
}
