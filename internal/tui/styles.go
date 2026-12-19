package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	pathStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	headerRow  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("249"))
	tcpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	udpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	scopeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	selStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("63"))
	confirmBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("203")).
			Padding(0, 1)
	shortcutKey    = lipgloss.NewStyle()
	shortcutDanger = lipgloss.NewStyle().Foreground(lipgloss.Color("168"))
	shortcutQuit   = lipgloss.NewStyle()
	shortcutLabel  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	shortcutSep    = lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
	shortcutBar    = lipgloss.NewStyle()
)
