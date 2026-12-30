// Package tui provides Beanstalk's interactive terminal views.
package tui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kpb/beanstalk/internal/beans"
	"github.com/kpb/beanstalk/internal/releases"
	"github.com/kpb/beanstalk/internal/terminal"
)

const (
	fixedLines          = 5
	defaultVisibleRows  = 5
	splitPaneWidth      = 100
	taskRefreshInterval = time.Second
)

var statuses = []string{"draft", "todo", "in-progress", "completed", "scrapped"}

// TaskList displays a keyboard-navigable list of beans.
type TaskList struct {
	beans             []beans.Bean
	rows              []taskRow
	collapsed         map[string]bool
	children          map[string]bool
	load              func(bool) ([]beans.Bean, error)
	claim             func(string) error
	edit              func(beans.Bean) (*exec.Cmd, error)
	updateStatus      func(string, string) error
	checkRelease      func() string
	newRelease        string
	actionMessage     string
	reloadErr         error
	statusErr         error
	showDetails       bool
	showArchived      bool
	requestedArchived bool
	showHelp          bool
	showStatus        bool
	showSearch        bool
	editing           bool
	searchQuery       string
	searchMatches     []beans.Bean
	searchCursor      int
	cursor            int
	offset            int
	detailOffset      int
	statusCursor      int
	width             int
	height            int
	windowHeight      int
	loadRequest       int
}

type taskRow struct {
	bean  beans.Bean
	depth int
	last  []bool
}

type taskListLoadedMessage struct {
	beans        []beans.Bean
	err          error
	showArchived bool
	request      int
	refresh      bool
}

type taskRefreshMessage struct{}

type taskStatusUpdatedMessage struct {
	err error
}

type taskClaimedMessage struct {
	id  string
	err error
}

type taskEditedMessage struct{ err error }

type releaseCheckedMessage string

// TaskListOption configures a task-list model.
type TaskListOption func(*TaskList)

// WithTaskLoader enables reloading tasks from the TUI.
func WithTaskLoader(load func(bool) ([]beans.Bean, error)) TaskListOption {
	return func(model *TaskList) {
		model.load = load
	}
}

// WithTaskClaimer enables claiming todo tasks from the TUI.
func WithTaskClaimer(claim func(string) error) TaskListOption {
	return func(model *TaskList) {
		model.claim = claim
	}
}

// WithTaskEditor enables opening the selected task in an external editor.
func WithTaskEditor(edit func(beans.Bean) (*exec.Cmd, error)) TaskListOption {
	return func(model *TaskList) {
		model.edit = edit
	}
}

// WithStatusUpdater enables changing a selected task's status from the TUI.
func WithStatusUpdater(update func(string, string) error) TaskListOption {
	return func(model *TaskList) {
		model.updateStatus = update
	}
}

// WithReleaseCheck enables a background release check when the TUI starts.
func WithReleaseCheck(check func() string) TaskListOption {
	return func(model *TaskList) {
		model.checkRelease = check
	}
}

// NewTaskList constructs a task-list model from already-loaded beans.
func NewTaskList(loaded []beans.Bean, options ...TaskListOption) TaskList {
	model := TaskList{beans: loaded, collapsed: make(map[string]bool)}
	for _, option := range options {
		option(&model)
	}
	model.rebuildRows()
	return model
}

func (m TaskList) Init() tea.Cmd {
	var refresh, check tea.Cmd
	if m.load != nil {
		refresh = nextTaskRefresh()
	}
	if m.checkRelease != nil {
		check = func() tea.Msg { return releaseCheckedMessage(m.checkRelease()) }
	}
	return tea.Batch(refresh, check)
}

func (m TaskList) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case releaseCheckedMessage:
		m.newRelease = string(message)
		m.resizeContent()
	case taskRefreshMessage:
		next := nextTaskRefresh()
		if m.load == nil || m.showStatus || m.editing {
			return m, next
		}
		load := m.requestRefresh()
		return m, tea.Batch(next, load)
	case tea.WindowSizeMsg:
		m.width = message.Width
		m.windowHeight = message.Height
		m.resizeContent()
	case taskListLoadedMessage:
		if message.request != m.loadRequest {
			return m, nil
		}
		if message.refresh && m.showStatus {
			return m, nil
		}
		m.editing = false
		if message.err != nil {
			m.reloadErr = message.err
			m.requestedArchived = m.showArchived
			m.clamp()
			return m, nil
		}
		m.reloadErr = nil
		m.showArchived = message.showArchived
		m.replaceBeans(message.beans)
		if m.showSearch {
			m.refreshSearch()
		}
	case taskStatusUpdatedMessage:
		if message.err != nil {
			m.statusErr = message.err
			return m, nil
		}
		m.showStatus = false
		m.statusErr = nil
		if m.load != nil && !m.editing {
			command := m.requestLoad()
			return m, command
		}
	case taskClaimedMessage:
		if message.err != nil {
			m.actionMessage = fmt.Sprintf("Claim failed: %v", message.err)
			m.clamp()
			return m, nil
		}
		m.actionMessage = "Claimed " + message.id
		m.clamp()
		if m.load != nil && !m.editing {
			command := m.requestLoad()
			return m, command
		}
	case taskEditedMessage:
		if message.err != nil {
			m.actionMessage = fmt.Sprintf("Editor failed: %v", message.err)
			m.clamp()
		}
		// Keep input paused until the reload arrives, even if the editor exited
		// with an error: the selected task may have changed or disappeared.
		if m.load != nil {
			command := m.requestLoad()
			return m, command
		}
		m.editing = false
	case tea.KeyPressMsg:
		if m.editing {
			return m, nil
		}
		if m.showStatus {
			return m.updateStatusPicker(message)
		}
		if m.showSearch {
			return m.updateSearch(message)
		}
		switch message.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "x":
			m.newRelease = ""
			m.resizeContent()
		case "?":
			m.showHelp = !m.showHelp
		case "/":
			m.showHelp = false
			m.showSearch = true
			m.searchQuery = ""
			m.refreshSearch()
		case "tab", "enter":
			if len(m.rows) > 0 {
				m.showDetails = !m.showDetails
				m.detailOffset = 0
			}
		case "esc":
			if m.showHelp {
				m.showHelp = false
			} else {
				m.showDetails = false
				m.detailOffset = 0
			}
		case "up", "k":
			if m.showDetails {
				m.scrollDetails(-1)
			} else {
				m.cursor--
			}
		case "down", "j":
			if m.showDetails {
				m.scrollDetails(1)
			} else {
				m.cursor++
			}
		case "home", "g":
			if m.showDetails {
				m.detailOffset = 0
			} else {
				m.cursor = 0
			}
		case "end", "G":
			if m.showDetails {
				m.scrollDetailsToEnd()
			} else {
				m.cursor = len(m.rows) - 1
			}
		case "left", "h":
			if !m.collapseCurrent() {
				m.selectParent()
			}
		case "right", "l":
			if !m.expandCurrent() {
				m.selectFirstChild()
			}
		case "r":
			if m.load != nil {
				command := m.requestLoad()
				return m, command
			}
		case "a":
			if m.load != nil {
				m.requestedArchived = !m.requestedArchived
				command := m.requestLoad()
				return m, command
			}
		case "e":
			command := m.openEditor()
			m.clamp()
			return m, command
		case "c":
			if m.claim != nil && len(m.rows) > 0 {
				selected := m.rows[m.cursor].bean
				if beans.IsArchived(selected) {
					m.actionMessage = "Archived tasks are read-only"
					m.clamp()
					return m, nil
				}
				if selected.Status != "todo" {
					m.actionMessage = "Only todo tasks can be claimed"
					m.clamp()
					return m, nil
				}
				m.actionMessage = ""
				return m, claimTask(m.claim, selected.ID)
			}
		case "s":
			m.openStatusPicker()
		}
		m.clamp()
	}
	return m, nil
}

func (m TaskList) View() tea.View {
	content := m.render()
	if m.showReleaseNotice() {
		label := truncate("New Beanstalk "+terminal.Text(m.newRelease)+" · x dismiss · README upgrade guide", m.width)
		content = ansi.SetHyperlink(releases.UpgradeURL) + label + ansi.SetHyperlink("") + "\n" + content
	}
	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = "Beanstalk"
	return view
}

func (m TaskList) showReleaseNotice() bool {
	return m.newRelease != "" && m.windowHeight != 1
}

func (m *TaskList) resizeContent() {
	m.height = m.windowHeight
	if m.showReleaseNotice() && m.height > 0 {
		m.height--
	}
	m.clamp()
}

func (m *TaskList) clamp() {
	if len(m.rows) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	m.cursor = max(0, min(m.cursor, len(m.rows)-1))
	rows := m.visibleRows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	m.offset = max(0, min(m.offset, max(0, len(m.rows)-rows)))
	m.clampDetailOffset()
}

func (m TaskList) visibleRows() int {
	if m.height <= 0 {
		return min(defaultVisibleRows, len(m.rows))
	}
	if m.height <= fixedLines {
		return 1
	}
	rows := m.height - fixedLines
	if !m.usesSplitPane() {
		rows -= len(m.notices())
	}
	return max(1, rows)
}

func (m TaskList) detailViewportHeight() int {
	if m.height <= 0 {
		return 0
	}
	return max(0, m.height-1)
}

func (m *TaskList) clampDetailOffset() {
	if !m.showDetails || len(m.rows) == 0 {
		m.detailOffset = 0
		return
	}
	viewportHeight := m.detailViewportHeight()
	if viewportHeight == 0 {
		m.detailOffset = 0
		return
	}
	m.detailOffset = max(0, min(m.detailOffset, max(0, len(m.detailLines())-viewportHeight)))
}

func (m *TaskList) scrollDetails(delta int) {
	m.detailOffset += delta
	m.clampDetailOffset()
}

func (m *TaskList) scrollDetailsToEnd() {
	m.detailOffset = len(m.detailLines())
	m.clampDetailOffset()
}

func (m TaskList) render() string {
	if m.showStatus {
		return m.statusPickerView()
	}
	if m.showSearch {
		return m.searchView()
	}
	if m.height > 0 && m.height <= fixedLines {
		return m.compactView()
	}
	if m.showHelp {
		return m.helpView()
	}
	if m.showDetails && len(m.rows) > 0 {
		return m.detailView()
	}
	if m.usesSplitPane() {
		return m.splitView()
	}
	return m.listView()
}

func (m TaskList) listView() string {
	var output strings.Builder
	title := fmt.Sprintf("Beanstalk tasks (%d)", len(m.beans))
	fmt.Fprintf(&output, "%s\n\n", heading("+-- "+title+" --+"))
	if len(m.beans) == 0 {
		output.WriteString("No beans found.\n")
		m.writeNotices(&output)
		output.WriteString("\n" + shortcut("q", "quit") + "\n")
		return output.String()
	}

	output.WriteString(muted("  ID                 | STATUS       | PRIORITY | TYPE      | PARENT        | TITLE") + "\n")
	end := min(len(m.rows), m.offset+m.visibleRows())
	for index := m.offset; index < end; index++ {
		row := m.rows[index]
		output.WriteString(taskRowView(row, m.children, m.collapsed, index == m.cursor, m.width))
		output.WriteByte('\n')
	}
	m.writeNotices(&output)
	help := shortcut("j/k", "navigate") + "  " + shortcut("h/l or left/right", "collapse/expand") + "  " + shortcut("g/G", "first/last") + "  " + shortcut("/", "search")
	if m.edit != nil && len(m.rows) > 0 {
		help += "  " + shortcut("e", "edit")
	}
	if m.load != nil {
		help += "  " + shortcut("r", "reload") + "  " + shortcut("a", m.archiveToggleLabel()[2:])
	}
	if len(m.rows) > 0 {
		help += "  " + shortcut("tab", "details")
		if m.claim != nil {
			help += "  " + shortcut("c", "claim")
		}
		if m.updateStatus != nil {
			help += "  " + shortcut("s", "status")
		}
	}
	output.WriteString("\n" + help + "  " + shortcut("?", "help") + "  " + shortcut("q", "quit") + "\n")
	return output.String()
}

func (m TaskList) writeNotices(output *strings.Builder) {
	for _, notice := range m.notices() {
		fmt.Fprintln(output, feedbackMessage(notice))
	}
}

func (m *TaskList) openEditor() tea.Cmd {
	if m.edit == nil || len(m.rows) == 0 {
		return nil
	}
	m.showHelp = false
	m.detailOffset = 0
	selected := m.rows[m.cursor].bean
	if beans.IsArchived(selected) {
		m.actionMessage = "Archived tasks are read-only"
		return nil
	}
	command, err := m.edit(selected)
	if err != nil {
		m.actionMessage = fmt.Sprintf("Cannot open editor: %v", err)
		return nil
	}
	m.actionMessage = ""
	m.loadRequest++ // Ignore any reload that began before the editor opened.
	m.editing = true
	return tea.ExecProcess(command, func(err error) tea.Msg {
		return taskEditedMessage{err: err}
	})
}

func (m *TaskList) openStatusPicker() {
	if m.updateStatus == nil || len(m.rows) == 0 {
		return
	}
	if beans.IsArchived(m.rows[m.cursor].bean) {
		m.actionMessage = "Archived tasks are read-only"
		return
	}
	m.showStatus = true
	m.statusErr = nil
	m.statusCursor = 0
	for index, status := range statuses {
		if status == m.rows[m.cursor].bean.Status {
			m.statusCursor = index
			break
		}
	}
}

func (m TaskList) updateStatusPicker(message tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "q", "ctrl+c", "esc":
		m.showStatus = false
		m.statusErr = nil
	case "up", "k":
		m.statusCursor = max(0, m.statusCursor-1)
	case "down", "j":
		m.statusCursor = min(len(statuses)-1, m.statusCursor+1)
	case "home", "g":
		m.statusCursor = 0
	case "end", "G":
		m.statusCursor = len(statuses) - 1
	case "enter":
		id := m.rows[m.cursor].bean.ID
		status := statuses[m.statusCursor]
		return m, updateTaskStatus(m.updateStatus, id, status)
	}
	return m, nil
}

func (m TaskList) compactView() string {
	title := fmt.Sprintf("Beanstalk tasks (%d)", len(m.beans))
	lines := []string{heading("+-- " + title + " --+")}
	notices := m.notices()
	if len(m.beans) == 0 {
		lines = append(lines, "No beans found.")
	} else if len(notices) == 0 || m.height > 3 {
		row := m.rows[m.cursor]
		lines = append(lines, taskRowView(row, m.children, m.collapsed, true, m.width))
	}
	for _, notice := range notices {
		lines = append(lines, truncate(feedbackMessage(notice), m.width))
	}
	lines = append(lines, shortcut("q", "quit"))
	return strings.Join(lines[:min(len(lines), m.height)], "\n") + "\n"
}

func feedbackMessage(message string) string {
	message = terminal.Text(message)
	if strings.HasPrefix(message, "Claimed ") {
		return styled(message, ansiGreen)
	}
	return styled(message, ansiRed)
}

func (m *TaskList) rebuildRows() {
	m.rows, m.children = flattenTaskTree(m.beans, m.collapsed)
	m.clamp()
}

func (m *TaskList) replaceBeans(loaded []beans.Bean) {
	selectedID := ""
	if len(m.rows) > 0 {
		selectedID = m.rows[m.cursor].bean.ID
	}
	m.beans = loaded
	m.expandAncestors(selectedID)
	m.rebuildRows()
	for index, row := range m.rows {
		if row.bean.ID == selectedID {
			m.cursor = index
			m.clamp()
			return
		}
	}
}

func (m *TaskList) expandAncestors(id string) {
	byID := make(map[string]beans.Bean, len(m.beans))
	for _, bean := range m.beans {
		byID[bean.ID] = bean
	}
	visited := make(map[string]bool)
	for id != "" && !visited[id] {
		visited[id] = true
		bean, found := byID[id]
		if !found {
			return
		}
		if bean.Parent != "" {
			m.collapsed[bean.Parent] = false
		}
		id = bean.Parent
	}
}

func (m *TaskList) requestLoad() tea.Cmd {
	return m.requestTaskLoad(false)
}

func (m *TaskList) requestRefresh() tea.Cmd {
	return m.requestTaskLoad(true)
}

func (m *TaskList) requestTaskLoad(refresh bool) tea.Cmd {
	m.loadRequest++
	return loadTasks(m.load, m.requestedArchived, m.loadRequest, refresh)
}

func nextTaskRefresh() tea.Cmd {
	return tea.Tick(taskRefreshInterval, func(time.Time) tea.Msg {
		return taskRefreshMessage{}
	})
}

func loadTasks(load func(bool) ([]beans.Bean, error), showArchived bool, request int, refresh bool) tea.Cmd {
	return func() tea.Msg {
		loaded, err := load(showArchived)
		return taskListLoadedMessage{beans: loaded, err: err, showArchived: showArchived, request: request, refresh: refresh}
	}
}

func (m TaskList) archiveToggleLabel() string {
	if m.showArchived {
		return "a hide archived"
	}
	return "a show archived"
}

func updateTaskStatus(update func(string, string) error, id, status string) tea.Cmd {
	return func() tea.Msg {
		return taskStatusUpdatedMessage{err: update(id, status)}
	}
}

func claimTask(claim func(string) error, id string) tea.Cmd {
	return func() tea.Msg {
		return taskClaimedMessage{id: id, err: claim(id)}
	}
}

func (m *TaskList) toggleCurrent() {
	if len(m.rows) == 0 {
		return
	}
	bean := m.rows[m.cursor].bean
	if !m.children[bean.ID] {
		return
	}
	m.collapsed[bean.ID] = !m.collapsed[bean.ID]
	m.rebuildRows()
}

func (m *TaskList) collapseCurrent() bool {
	if len(m.rows) == 0 {
		return false
	}
	id := m.rows[m.cursor].bean.ID
	if !m.children[id] || m.collapsed[id] {
		return false
	}
	m.collapsed[id] = true
	m.rebuildRows()
	return true
}

func (m *TaskList) expandCurrent() bool {
	if len(m.rows) == 0 {
		return false
	}
	id := m.rows[m.cursor].bean.ID
	if !m.children[id] || !m.collapsed[id] {
		return false
	}
	m.collapsed[id] = false
	m.rebuildRows()
	return true
}

func (m *TaskList) selectParent() {
	if len(m.rows) == 0 || m.rows[m.cursor].depth == 0 {
		return
	}
	depth := m.rows[m.cursor].depth
	for index := m.cursor - 1; index >= 0; index-- {
		if m.rows[index].depth < depth {
			m.cursor = index
			return
		}
	}
}

func (m *TaskList) selectFirstChild() {
	if m.cursor+1 < len(m.rows) && m.rows[m.cursor+1].depth > m.rows[m.cursor].depth {
		m.cursor++
	}
}

func treeTitle(row taskRow, children, collapsed map[string]bool) string {
	return treeLabel(row, children, collapsed, row.bean.Title)
}

func treeLabel(row taskRow, children, collapsed map[string]bool, label string) string {
	marker := ""
	if children[row.bean.ID] {
		if collapsed[row.bean.ID] {
			marker = "+"
		}
	}
	if row.depth == 0 {
		if marker != "" {
			return marker + " " + label
		}
		return label
	}
	if len(row.last) != row.depth {
		return strings.Repeat("  ", row.depth) + markerPrefix(marker) + label
	}

	var output strings.Builder
	for index := 0; index < len(row.last)-1; index++ {
		if row.last[index] {
			output.WriteString("   ")
		} else {
			output.WriteString("│  ")
		}
	}
	if row.last[len(row.last)-1] {
		output.WriteString("└─")
	} else {
		output.WriteString("├─")
	}
	output.WriteString(markerPrefix(marker) + label)
	return output.String()
}

func markerPrefix(marker string) string {
	if marker == "" {
		return ""
	}
	return marker + " "
}

func flattenTaskTree(loaded []beans.Bean, collapsed map[string]bool) ([]taskRow, map[string]bool) {
	byID := make(map[string]int, len(loaded))
	for index, bean := range loaded {
		if _, found := byID[bean.ID]; !found {
			byID[bean.ID] = index
		}
	}

	children := make(map[string][]int, len(loaded))
	roots := make([]int, 0, len(loaded))
	for index, bean := range loaded {
		if bean.Parent == "" {
			roots = append(roots, index)
			continue
		}
		if _, found := byID[bean.Parent]; !found {
			roots = append(roots, index)
			continue
		}
		children[bean.Parent] = append(children[bean.Parent], index)
	}

	hasChildren := make(map[string]bool, len(children))
	for parent := range children {
		hasChildren[parent] = true
	}
	rows := make([]taskRow, 0, len(loaded))
	visited := make([]bool, len(loaded))
	var visit func(int, int, bool, []bool)
	visit = func(index, depth int, visible bool, last []bool) {
		if visited[index] {
			return
		}
		visited[index] = true
		bean := loaded[index]
		if visible {
			rows = append(rows, taskRow{bean: bean, depth: depth, last: append([]bool(nil), last...)})
		}
		for childIndex, child := range children[bean.ID] {
			visit(child, depth+1, visible && !collapsed[bean.ID], append(last, childIndex == len(children[bean.ID])-1))
		}
	}
	for _, root := range roots {
		visit(root, 0, true, nil)
	}
	for index := range loaded {
		visit(index, 0, true, nil)
	}
	return rows, hasChildren
}

func truncate(value string, width int) string {
	if width <= 0 || displayWidth(value) <= width {
		return value
	}
	if width <= 3 {
		return truncateANSI(value, width)
	}
	return truncateANSI(value, width-3) + "..."
}

func displayWidth(value string) int {
	width := 0
	for index := 0; index < len(value); {
		if end, found := ansiSequenceEnd(value, index); found {
			index = end
			continue
		}
		_, size := runeAt(value, index)
		width++
		index += size
	}
	return width
}

func truncateANSI(value string, width int) string {
	var output strings.Builder
	used := 0
	styled := false
	for index := 0; index < len(value) && used < width; {
		if end, found := ansiSequenceEnd(value, index); found {
			output.WriteString(value[index:end])
			styled = value[index:end] != ansiReset
			index = end
			continue
		}
		rune, size := runeAt(value, index)
		output.WriteRune(rune)
		used++
		index += size
	}
	if styled {
		output.WriteString(ansiReset)
	}
	return output.String()
}

func ansiSequenceEnd(value string, start int) (int, bool) {
	if start+2 > len(value) || value[start] != '\x1b' || value[start+1] != '[' {
		return 0, false
	}
	for index := start + 2; index < len(value); index++ {
		if value[index] == 'm' {
			return index + 1, true
		}
	}
	return 0, false
}

func runeAt(value string, index int) (rune, int) {
	for _, rune := range value[index:] {
		return rune, len(string(rune))
	}
	return 0, 0
}
