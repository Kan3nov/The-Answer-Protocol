package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/qa3boos/tap/client"
	"github.com/qa3boos/tap/server"
)

const (
	cmdBufferSize = 5
)

type model struct {
	ti         textinput.Model
	vp         viewport.Model
	keys       help.KeyMap
	help       help.Model
	list       list.Model
	con        *client.ConMutex
	cmdSearch  bool
	commands   []string
	cmdOrder   int
	currentCmd string
	focus      int
	header     string
	footer     string
	output     string
	width      int
	height     int
}

var (
	textStyle = func() lipgloss.Style {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e5e5e5"))
	}
	blurredStyle = func() lipgloss.Style {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#858482"))
	}
	titleStyle = func() lipgloss.Style {
		b := lipgloss.RoundedBorder()
		b.Right = "├"
		return lipgloss.NewStyle().BorderStyle(b).Padding(0, 1).Foreground(lipgloss.Color("#1E1E24"))
	}()
	outputStyle = func(width int) lipgloss.Style {
		return lipgloss.NewStyle().
			Background(lipgloss.Color("#161B22")).
			Border(lipgloss.Border{
				Left: "▌",
			}).
			BorderForeground(lipgloss.Color("#297373")).
			Padding(0, 1).Width(width - 1).Height(3)
	}
	focusStyle = func() lipgloss.Style {
		b := lipgloss.NormalBorder()
		b.Left = "┃"
		return lipgloss.NewStyle().
			Border(b, false, false, false, true).
			BorderForeground(lipgloss.Color("#e9c46a"))
	}
)

type item struct {
	title, desc string
}

func (i item) Title() string { return i.title }

func (i item) Description() string { return i.desc }

func (i item) FilterValue() string { return i.title }

type keyMapCmd struct {
	Up     key.Binding
	Down   key.Binding
	Tab    key.Binding
	Help   key.Binding
	Quit   key.Binding
	Enter  key.Binding
	Search key.Binding
}

func (k keyMapCmd) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMapCmd) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.Tab, k.Enter},
		{k.Search, k.Quit},
		{k.Help},
	}
}

type keyMapLog struct {
	Up   key.Binding
	Down key.Binding
	Tab  key.Binding
	Help key.Binding
	Quit key.Binding
}

func (k keyMapLog) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMapLog) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.Tab, k.Help},
		{k.Quit},
	}
}

var logKeys keyMapLog = keyMapLog{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "previous message"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "next message"),
	),
	Quit: key.NewBinding(
		key.WithKeys("esc", "ctrl+c"),
		key.WithHelp("esc", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch pane"),
	),
}

var cmdKeys keyMapCmd = keyMapCmd{
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("↑", "previous command"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("↓", "next command"),
	),
	Quit: key.NewBinding(
		key.WithKeys("esc", "ctrl+c"),
		key.WithHelp("esc", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch pane"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "send command"),
	),
	Search: key.NewBinding(
		key.WithKeys("!"),
		key.WithHelp("!", "search commands"),
	),
}

func initialModel(con *client.ConMutex) model {
	ti := textinput.New()
	ti.Placeholder = "Enter a command"
	ti.SetVirtualCursor(true)
	ti.Focus()
	ti.CharLimit = 1024
	vp := viewport.New(viewport.WithWidth(10), viewport.WithHeight(10))
	vp.YPosition = 0
	items := []list.Item{
		item{"CHAT GLOBAL", "Send a message to the global scope"},
		item{"CHAT ROOM", "Send a message to current room scope"},
		item{"CHAT GROUP", "Send a message to current group scope"},
		item{"CONNECT", "connect to the server"},
		item{"LOOK", "Retrieve current room state"},
		item{"MOVE", "Move player to adjacent room"},
		item{"QUIT", "Gracefully terminate connection"},
		item{"WHO", "Query total player count"},
		item{"GROUP CREATE", "Create a new player groupt"},
		item{"GROUP INVITE", "Invite player to current group"},
		item{"GROUP JOIN", "Join an existing group"},
		item{"GROUP LEAVE", "Leave current group"},
		item{"TAKE", "Acquire item from current room"},
		item{"DROP", "Release item to current room"},
		item{"INVENTORY", "List player's current items"},
		item{"TALK", "Interact with non-player character"},
		item{"FIGHT", "Initiate combat with an enemy NPC"},
		item{"STATUS", "Get player's current health and combat status"},
		item{"QUEST", "Request quest from quest-giver NPC"},
		item{"QUESTS", "List all player's active and completed quests"},
		item{"INSPECT", "Inspect an item and display its details"},
		item{"BASEATTACK", "Inflect a base attack to an enemy (fight only command)"},
		item{"SPECIAL", "Inflect a special attack to an enemy (fight only command)"},
		item{"CRITICAL", "Attempt dealing additional damage with a critical hit (fight only command)"},
		item{"FLEE", "Stop fighting for a penalty (fight only command)"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Command Index"
	return model{ti: ti, help: help.New(), keys: cmdKeys, vp: vp, list: l, con: con}
}

func (m model) getVerticalMargin() int {
	tiHeight := lipgloss.Height(m.ti.View())
	outputHeight := lipgloss.Height(outputStyle(m.width).Render(m.output))
	headerHeight := lipgloss.Height(m.header)
	footerHeight := lipgloss.Height(m.footer)
	helpHeight := lipgloss.Height(m.help.View(m.keys))
	verticalMarginHeight := tiHeight + outputHeight + headerHeight + footerHeight + helpHeight
	return verticalMarginHeight
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var new_model tea.Model
	var cmds []tea.Cmd
	if m.cmdSearch {
		m.list.SetSize(m.width, m.height)
		return m.cmdSearchUpdate(msg)
	}
	if m.focus == 0 {
		new_model, cmd = m.cmdUpdate(msg)
		m = new_model.(model)
		cmds = append(cmds, cmd)
	} else {
		new_model, cmd = m.msgViewUpdate(msg)
		m = new_model.(model)
		cmds = append(cmds, cmd)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.header = headerView("Global Chat", m.width)
		m.footer = footerView(m.width)
		m.help.SetWidth(m.width)
		m.vp.SetWidth(msg.Width)
	case server.Msg:
		if msg.Type == "response" {
			m.output = stylizeResonse(msg.Body)
			if msg.Body == "OK bye" {
				return m, tea.Quit
			}
		} else {
			m.vp.SetContent(m.vp.GetContent() + "> " + msg.Body + "\n")
		}
	case error:
		m.vp.SetContent(m.vp.GetContent() + "[ERROR]" + msg.Error() + "\n")
	}
	if _, ok := msg.(tea.KeyPressMsg); !ok {
		m.vp, cmd = m.vp.Update(msg)
		cmds = append(cmds, cmd)
		m.ti, cmd = m.ti.Update(msg)
		cmds = append(cmds, cmd)
	}
	m.vp.SetHeight(m.height - m.getVerticalMargin())
	return m, tea.Batch(cmds...)
}

func (m model) cmdSearchUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "q":
			if m.list.FilterInput.Focused() {
				m.list, cmd = m.list.Update(msg)
				return m, cmd
			}
			m.cmdSearch = false
			m.list.SetFilterText("")
			return m, nil
		case "enter":
			if m.list.FilterInput.Focused() {
				m.list, cmd = m.list.Update(msg)
				return m, cmd
			} else {
				i, err := m.list.SelectedItem().(item)
				if !err {
					return m, nil
				}
				m.ti.SetValue(i.title)
				m.cmdSearch = false
				m.list.SetFilterText("")
				return m, nil
			}
		}
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	}
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) cmdUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "enter":
			input := m.ti.Value()
			input = strings.TrimSpace(input)
			m.ti.SetValue("")
			if input != "" {
				client.SendMsg(m.con, "command", input)
				if len(m.commands) < cmdBufferSize {
					m.commands = append(m.commands, input)
				} else {
					for idx := 0; idx < cmdBufferSize-1; idx++ {
						m.commands[idx] = m.commands[idx+1]
					}
					m.commands[cmdBufferSize-1] = input
				}
				m.cmdOrder = len(m.commands)
				m.vp.ScrollDown(1)
			}
			return m, nil
		case "tab":
			m.focus = 1
			m.ti.Blur()
			m.keys = logKeys
		case "!":
			m.cmdSearch = true
			m.list.FilterInput.Blur()
		case "?":
			m.help.ShowAll = !m.help.ShowAll
		case "up":
			if m.cmdOrder == len(m.commands) {
				m.currentCmd = m.ti.Value()
			}
			if m.cmdOrder > 0 {
				m.cmdOrder--
				m.ti.SetValue(m.commands[m.cmdOrder])
				m.ti.SetCursor(len(m.commands[m.cmdOrder]) + 1)
			}
		case "down":
			if m.cmdOrder < len(m.commands)-1 {
				m.cmdOrder++
				m.ti.SetValue(m.commands[m.cmdOrder])
				m.ti.SetCursor(len(m.commands[m.cmdOrder]) + 1)
			} else if m.cmdOrder == len(m.commands)-1 {
				m.ti.SetValue(m.currentCmd)
				m.ti.SetCursor(len(m.commands[m.cmdOrder]) + 1)
				m.cmdOrder = len(m.commands)
			}
		default:
			var cmd tea.Cmd
			m.ti, cmd = m.ti.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m model) msgViewUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.focus = 0
			cmds = append(cmds, textinput.Blink)
			m.ti.Focus()
			m.vp.GotoBottom()
			m.keys = cmdKeys
		case "?":
			m.help.ShowAll = !m.help.ShowAll
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			cmds = append(cmds, cmd)
		}
	}
	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	var s string
	var v tea.View
	m.ti.Prompt = " "
	m.ti.SetStyles(textinput.Styles{
		Focused: textinput.StyleState{
			Text:        textStyle(),
			Placeholder: blurredStyle(),
		},
		Blurred: textinput.StyleState{
			Text:        blurredStyle(),
			Placeholder: blurredStyle(),
		},
	})
	m.list.Styles = list.Styles{}
	if m.cmdSearch {
		s = m.list.View()
		v := tea.NewView(s)
		v.AltScreen = true
		v.BackgroundColor = lipgloss.Color("#0a1128")
		return v
	} else if m.focus == 0 {
		s = lipgloss.JoinVertical(lipgloss.Left,
			m.header,
			m.vp.View(),
			m.footer,
			focusStyle().Render(m.ti.View()),
			outputStyle(m.width).Render(m.output),
			m.help.View(m.keys))
		v = tea.NewView(s)
	} else {
		s = lipgloss.JoinVertical(lipgloss.Left,
			m.header,
			focusStyle().Render(m.vp.View()),
			m.footer,
			m.ti.View(),
			outputStyle(m.width).Render(m.output),
			m.help.View(m.keys))
		v = tea.NewView(s)
	}
	v.AltScreen = true
	v.BackgroundColor = lipgloss.Color("#0a1128")
	return v
}

func RunProgram(p *tea.Program) {
	p.Run()
}

func headerView(s string, width int) string {
	title := titleStyle.Render(s)
	line := strings.Repeat("─", max(0, width-lipgloss.Width(title)))
	return lipgloss.JoinHorizontal(lipgloss.Center, title, line)
}

func footerView(width int) string {
	line := strings.Repeat("─", width)
	return lipgloss.JoinHorizontal(lipgloss.Center, line)
}

func stylizeResonse(response string) string {
	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#03a200")).Background(lipgloss.Color("#161B22"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#b60000")).Background(lipgloss.Color("#161B22"))
	textStyle := textStyle().Background(lipgloss.Color("#161B22"))
	if strings.HasPrefix(response, "OK") {
		response = okStyle.Render(response[:2]) + textStyle.Render(response[2:])
	} else if strings.HasPrefix(response, "ERR") {
		response = errStyle.Render(response)
	} else {
		response = textStyle.Render(response)
	}
	return response
}
