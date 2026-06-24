package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"envdiff/internal/envdiff"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F8F8F2")).
			Background(lipgloss.Color("#7C3AED")).
			Padding(0, 1)

	subtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280"))

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#D1D5DB")).
			Padding(1, 2).
			MarginTop(1)

	addedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#047857"))

	removedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B91C1C"))

	changedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B45309"))

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#111827"))

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#374151"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#047857"))
)

type model struct {
	leftPath  string
	rightPath string
	leftEnv   envdiff.Env
	rightEnv  envdiff.Env
	diff      envdiff.Diff
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: envdiff LEFT.env RIGHT.env")
		// 0 means successful execution and 1,2 means some errors occured
		// and btw stderr has file descriptor 2
		os.Exit(2)
	}

	leftPath := os.Args[1]
	rightPath := os.Args[2]

	leftBytes, err := os.ReadFile(leftPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading left file:", err)
		os.Exit(1)
	}

	rightBytes, err := os.ReadFile(rightPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading right file:", err)
		os.Exit(1)
	}

	leftEnv, err := envdiff.Parse(string(leftBytes))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error parsing left file:", err)
		os.Exit(1)
	}

	rightEnv, err := envdiff.Parse(string(rightBytes))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error parsing right file:", err)
		os.Exit(1)
	}

	diff := envdiff.Compare(leftEnv, rightEnv)
	m := model{
		leftPath:  leftPath,
		rightPath: rightPath,
		leftEnv:   leftEnv,
		rightEnv:  rightEnv,
		diff:      diff,
	}

	finalModel, err := tea.NewProgram(m, tea.WithInput(nil), tea.WithoutRenderer()).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error rendering diff:", err)
		os.Exit(1)
	}
	fmt.Print(finalModel.(model).View())

	if diff.Empty() {
		os.Exit(0)
	}

	os.Exit(1)
}

func (m model) Init() tea.Cmd {
	return tea.Quit
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

func (m model) View() string {
	var report string
	report += titleStyle.Render("envdiff") + "\n"
	report += subtleStyle.Render(fmt.Sprintf("%s -> %s", m.leftPath, m.rightPath)) + "\n"
	report += fmt.Sprintf(
		"\n%s\n",
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			stat("left", len(m.leftEnv)),
			stat("right", len(m.rightEnv)),
			stat("added", len(m.diff.Added)),
			stat("removed", len(m.diff.Removed)),
			stat("changed", len(m.diff.Changed)),
		),
	)

	if m.diff.Empty() {
		report += panelStyle.BorderForeground(lipgloss.Color("#A7F3D0")).Render(successStyle.Render("No differences found."))
		return report + "\n"
	}

	if len(m.diff.Added) > 0 {
		report += section("Added", addedStyle, renderAdded(m.diff.Added)) + "\n"
	}

	if len(m.diff.Removed) > 0 {
		report += section("Removed", removedStyle, renderRemoved(m.diff.Removed)) + "\n"
	}

	if len(m.diff.Changed) > 0 {
		report += section("Changed", changedStyle, renderChanged(m.diff.Changed)) + "\n"
	}

	return report
}

func stat(label string, value int) string {
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#E5E7EB")).
		Padding(0, 1).
		MarginRight(1).
		Render(fmt.Sprintf("%s %s", subtleStyle.Render(label), keyStyle.Render(fmt.Sprint(value))))
}

func section(title string, accent lipgloss.Style, body string) string {
	header := accent.Bold(true).Render(title)
	return panelStyle.Render(header + "\n\n" + body)
}

func renderAdded(changes []envdiff.Change) string {
	var out string
	for i, change := range changes {
		out += fmt.Sprintf("%s %s=%s", addedStyle.Render("+"), keyStyle.Render(change.Key), valueStyle.Render(change.Right))
		if i < len(changes)-1 {
			out += "\n"
		}
	}
	return out
}

func renderRemoved(changes []envdiff.Change) string {
	var out string
	for i, change := range changes {
		out += fmt.Sprintf("%s %s=%s", removedStyle.Render("-"), keyStyle.Render(change.Key), valueStyle.Render(change.Left))
		if i < len(changes)-1 {
			out += "\n"
		}
	}
	return out
}

func renderChanged(changes []envdiff.Change) string {
	var out string
	for i, change := range changes {
		out += fmt.Sprintf("%s %s\n", changedStyle.Render("~"), keyStyle.Render(change.Key))
		out += fmt.Sprintf("  %s %s\n", removedStyle.Render("left "), valueStyle.Render(change.Left))
		out += fmt.Sprintf("  %s %s", addedStyle.Render("right"), valueStyle.Render(change.Right))
		if i < len(changes)-1 {
			out += "\n\n"
		}
	}
	return out
}
