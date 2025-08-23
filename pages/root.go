package pages

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
)

type page interface {
	pageInit(pageAttributes) tea.Model

	Init() tea.Cmd

	Update(tea.Msg) (tea.Model, tea.Cmd)

	View() string
}

func Root(renderer *lipgloss.Renderer, pty ssh.Pty) rootModel {
	m := rootModel{
		attrs: pageAttributes{
			renderer: renderer,
			pty:      pty,
		},
	}
	m.currentScreen = homeModel{}.pageInit(m.attrs)
	return m
}

type pageAttributes struct {
	renderer *lipgloss.Renderer
	pty      ssh.Pty
}

type rootModel struct {
	attrs         pageAttributes
	currentScreen tea.Model
}

func (m rootModel) Init() tea.Cmd {
	return m.currentScreen.Init()
}

func (m rootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	pageModel, pageCmd := m.currentScreen.Update(msg)
	m.currentScreen = pageModel
	return m, pageCmd
}

func (m rootModel) View() string {
	return m.currentScreen.View()
}

func (m rootModel) switchScreen(model page, attrs pageAttributes) (tea.Model, tea.Cmd) {
	m.currentScreen = model.pageInit(attrs)
	return m.currentScreen, model.Init()
}
