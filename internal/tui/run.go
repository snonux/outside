package tui

import (
	"encoding/base64"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"git.buetow.org/outside/internal/app"
)

// Run shows the screen until it is left.
func Run(a *app.App) error {
	if os.Getenv("COLORTERM") == "" && os.Getenv("TMUX") != "" {
		lipgloss.SetColorProfile(termenv.ANSI256)
	}
	m := New(a, lipgloss.HasDarkBackground())
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

// copyText hands text to the terminal's clipboard.
func copyText(s string) tea.Cmd {
	return func() tea.Msg {
		seq := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(s)) + "\a"
		if os.Getenv("TMUX") != "" {
			seq = "\x1bPtmux;\x1b" + seq + "\x1b\\"
		}
		_, _ = os.Stdout.WriteString(seq)
		return nil
	}
}
