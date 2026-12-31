package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"uuid"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wojtek0123/lighthouse-tui/internal/store"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/components"
	"github.com/wojtek0123/lighthouse-tui/internal/ui/styles"
)

const versionFlag = "--version"

type reportsViewKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Choose key.Binding
	Toggle key.Binding
	New    key.Binding
	Help   key.Binding
	Quit   key.Binding
}

func (k reportsViewKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.New, k.Choose, k.Toggle, k.Quit}
}

func (k reportsViewKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Choose, k.Toggle, k.Quit},
	}
}

var reportsViewKeys = reportsViewKeyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "move down"),
	),
	Choose: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "choose"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("space"),
		key.WithHelp("space", "collapse/expand row"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	New: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "new report"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

var (
	genericLabel = map[string]string{
		"chromeVersion":     "Chrome version",
		"lighthouseVersion": "Lighthouse version",
	}
	lhLabel = map[string]string{
		"accessibility":   "Avg a11y",
		"performance":     "Avg perf",
		"seo":             "Avg SEO",
		"bestPractices":   "Avg bp",
		"agenticBrowsing": "Avg agentic",
	}
	statsLabel = map[string]string{
		"hosts":   "Hosts",
		"reports": "Reports",
	}
)

// LighthouseVersionMsg is a Bubble tea message dispatched when lighthouse version is fetched.
type LighthouseVersionMsg struct {
	version string
}

// ChromeVersionMsg is a Bubble tea message dispatched when chrome version is fetched.
type ChromeVersionMsg struct {
	version string
}

// ReportSelectedMsg is a Bubble tea message dispatched when report is selected.
type ReportSelectedMsg struct {
	ID uuid.UUID
}

// ReportDeletedMsg is a Bubble tea message dispatched when summary report is deleted.
type ReportDeletedMsg struct {
	Hostname string
	ID       uuid.UUID
}

// HostnameDeletedMsg is a Bubble tea message dispatched when summary report is deleted.
type HostnameDeletedMsg struct {
	Hostname     string
	IDs          []uuid.UUID
	Err          error
	IsAllDeleted bool
}

// DeletedHostnameMsg is a Bubble tea message dispatched when all reports are deleted which belongs to a deleted hostname.
type DeletedHostnameMsg struct{}

// ReportsView represents state of the view.
type ReportsView struct {
	grouped         store.GroupedSummaries
	expandableTable *components.ExpandableTable

	summaryStore *store.SummaryStore
	reportStore  *store.ReportStore

	visibleHeader bool
	width, height int

	lhVersion     string
	chromeVersion string

	totalHosts   int
	totalReports int

	a11y    float64
	perf    float64
	bp      float64
	seo     float64
	agentic float64

	help help.Model
}

// NewReportsView creates new instance of ReportListView.
func NewReportsView(summaryStore *store.SummaryStore, reportStore *store.ReportStore) *ReportsView {
	return &ReportsView{
		expandableTable: components.NewExpandableTable(),
		grouped:         store.NewGroupedSummaries(),
		summaryStore:    summaryStore,
		reportStore:     reportStore,
		visibleHeader:   true,
		chromeVersion:   "Checking...",
		lhVersion:       "Checking...",
		help:            help.New(),
	}
}

// Update states of the ReportListView.
func (v *ReportsView) Update(msg tea.Msg) (*ReportsView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "d":
			return v.deleteRow()
		case enterKey:
			return v.selectReport()
		case "h":
			v.visibleHeader = !v.visibleHeader
			v.calculateTableHeight()
			return v, nil
		}
	case LighthouseVersionMsg:
		v.lhVersion = msg.version
		return v, nil
	case ChromeVersionMsg:
		v.chromeVersion = msg.version
		return v, nil
	case HostnameDeletedMsg:
		if msg.IsAllDeleted {
			delete(v.grouped, msg.Hostname)
		} else {
			for _, id := range msg.IDs {
				v.omitSummary(msg.Hostname, id)
			}
		}

		v.updateTableRows()
		v.calculateLhStats()

		return v, nil
	case ReportDeletedMsg:
		log.Printf("DELTED host: %s, id: %s", msg.Hostname, msg.ID)
		v.omitSummary(msg.Hostname, msg.ID)
		v.calculateLhStats()
		return v, nil
	case SummariesLoadedMsg:
		v.grouped = msg.summaries.GroupByHostname()
		v.updateTableRows()
		v.calculateLhStats()
		return v, nil
	case SummaryInsertedMsg:
		v.insertSummary(msg.summary)
		v.calculateLhStats()
		return v, nil
	}

	var cmd tea.Cmd
	v.expandableTable, cmd = v.expandableTable.Update(msg)

	return v, cmd
}

// LhVersion returns lighthouse cli version.
func (v ReportsView) LhVersion() string {
	return v.lhVersion
}

// ChromeVersion returns chrome or chromium version.
func (v ReportsView) ChromeVersion() string {
	return v.chromeVersion
}

func (v *ReportsView) insertSummary(s store.Summary) {
	h := s.Hostname()
	v.grouped[h] = append(v.grouped[h], s)
	v.updateTableRows()
}

// deleteReport reports whether the report was removed. It can return true
// with a non-nil error if only the tmp file cleanup failed.
func (v ReportsView) deleteReport(id uuid.UUID) (bool, error) {
	if err := v.summaryStore.SoftDelete(id); err != nil {
		return false, fmt.Errorf("delete summary %s: %w", id, err)
	}

	if err := v.reportStore.SoftDelete(id); err != nil {
		return false, errors.Join(
			fmt.Errorf("delete report %s: %w", id, err),
			v.summaryStore.Restore(id),
		)
	}

	return true, errors.Join(
		v.summaryStore.HardDelete(id),
		v.reportStore.HardDelete(id),
	)
}

func (v ReportsView) deleteHostname(hostname string, ids []uuid.UUID) tea.Cmd {
	ids = slices.Clone(ids)

	return func() tea.Msg {
		errs := make([]error, 0, len(ids))
		deleted := make([]uuid.UUID, 0, len(ids))

		for _, id := range ids {
			ok, err := v.deleteReport(id)
			if ok {
				deleted = append(deleted, id)
			}
			errs = append(errs, err)
		}

		return HostnameDeletedMsg{
			Hostname:     hostname,
			IDs:          deleted,
			Err:          errors.Join(errs...),
			IsAllDeleted: len(deleted) == len(ids),
		}
	}
}

func (v *ReportsView) omitSummary(hostname string, id uuid.UUID) {
	summaries := v.grouped[hostname]

	i := slices.IndexFunc(summaries, func(s store.Summary) bool {
		return s.ID == id
	})
	if i == -1 {
		return
	}

	v.grouped[hostname] = slices.Delete(v.grouped[hostname], i, i+1)

	if len(v.grouped[hostname]) == 0 {
		delete(v.grouped, hostname)
	}

	log.Printf("%v", v.grouped)

	v.updateTableRows()
}

func (v *ReportsView) updateTableRows() {
	hostnames := slices.Sorted(maps.Keys(v.grouped))
	rows := make([]components.TableRow, 0, len(hostnames))

	for _, h := range hostnames {
		v.grouped[h].Sort()

		rows = append(rows, components.TableRow{
			ID:       h,
			Values:   []string{h},
			Children: buildRowChildren(v.grouped[h]),
		})
	}

	v.expandableTable.SetRows(rows)
}

func (v *ReportsView) deleteReportCmd(hostname string, id uuid.UUID) tea.Cmd {
	return func() tea.Msg {
		if err := v.summaryStore.SoftDelete(id); err != nil {
			return ThrowError(err)
		}

		if err := v.reportStore.SoftDelete(id); err != nil {
			if rerr := v.summaryStore.Restore(id); rerr != nil {
				err = errors.Join(err, rerr)
			}

			return ThrowError(err)
		}

		if err := v.summaryStore.HardDelete(id); err != nil {
			return ThrowError(err)
		}

		return ReportDeletedMsg{
			Hostname: hostname,
			ID:       id,
		}
	}
}

func buildChildRow(s store.Summary) components.TableChildRow {
	return components.TableChildRow{
		ID: s.ID.String(),
		Values: []string{
			s.Path(),
			strconv.Itoa(s.Scores.Performance),
			strconv.Itoa(s.Scores.Accessibility),
			strconv.Itoa(s.Scores.BestPractices),
			strconv.Itoa(s.Scores.SEO),
			s.CreatedAt.Format("2006-01-02 15:04"),
			// timeAgo(summary.CreatedAt),
		},
	}
}

func buildRowChildren(ss store.Summaries) []components.TableChildRow {
	rows := make([]components.TableChildRow, 0, len(ss))

	for _, s := range ss {
		rows = append(rows, buildChildRow(s))
	}

	return rows
}

func (v *ReportsView) updateTableHeaders(width int) {
	var headers = []components.TableHeader{
		{Title: "Host / Page", Width: width - 70},
		{Title: "Perf", Width: 10},
		{Title: "A11Y", Width: 10},
		{Title: "BP", Width: 10},
		{Title: "SEO", Width: 10},
		{Title: "Date", Width: 30},
	}

	v.expandableTable.SetHeaders(headers)
}

// View renders ReportListView layout.
func (v ReportsView) View() string {
	if len(v.expandableTable.Rows()) == 0 {
		message := lipgloss.Place(v.width, v.height, lipgloss.Center, lipgloss.Center, styles.MutedMessageStyles.Render(lipgloss.JoinVertical(lipgloss.Center, "No reports to show", "Press 'n' to generate a new report")))

		if v.visibleHeader {
			return lipgloss.JoinVertical(lipgloss.Top, v.renderHeader(), message)
		}

		return message
	}

	if v.visibleHeader {
		return lipgloss.JoinVertical(lipgloss.Left, v.renderHeader(), v.expandableTable.View())
	}

	return v.expandableTable.View()
}

func (v *ReportsView) calculateLhStats() {
	if v.grouped == nil {
		return
	}

	totalHosts := len(slices.Collect(maps.Keys(v.grouped)))
	totalReports := 0
	a11y := 0
	perf := 0
	seo := 0
	bp := 0
	agentic := 0

	for _, rs := range v.grouped {
		totalReports += len(rs)
		for _, r := range rs {
			a11y += r.Scores.Accessibility
			perf += r.Scores.Performance
			bp += r.Scores.BestPractices
			seo += r.Scores.SEO
			agentic += r.Scores.AgenticBrowsing
		}
	}

	if totalReports == 0 {
		v.totalHosts = totalHosts
		v.totalReports = totalReports
		v.perf = 0
		v.a11y = 0
		v.bp = 0
		v.seo = 0
		v.agentic = 0
		return
	}

	v.totalHosts = totalHosts
	v.totalReports = totalReports
	v.perf = float64(perf) / float64(totalReports)
	v.a11y = float64(a11y) / float64(totalReports)
	v.bp = float64(bp) / float64(totalReports)
	v.seo = float64(seo) / float64(totalReports)
	v.agentic = float64(agentic) / float64(totalReports)
}

func (v ReportsView) renderHeader() string {
	if v.grouped == nil {
		return ""
	}

	w := v.width - lipgloss.Width(SmallLogo)
	genericWidth := w / 3
	lhWidth := w / 3
	countsWidth := w - genericWidth - lhWidth

	return styles.BottomBorder.Render(lipgloss.JoinHorizontal(
		lipgloss.Left,
		v.renderGenericInfo(genericWidth),
		v.renderLhScores(lhWidth),
		v.renderReportCounts(countsWidth),
		SmallLogo,
	))
}

func (v ReportsView) renderReportCounts(w int) string {
	statsWidth := maxLabelWidth(slices.Collect(maps.Values(statsLabel)))

	return lipgloss.NewStyle().Width(w).Render(lipgloss.JoinVertical(
		lipgloss.Left,
		field(statsLabel["hosts"], strconv.Itoa(v.totalHosts), statsWidth),
		field(statsLabel["reports"], strconv.Itoa(v.totalReports), statsWidth),
	))
}

func (v ReportsView) renderLhScores(w int) string {
	lhWidth := maxLabelWidth(slices.Collect(maps.Values(lhLabel)))

	return lipgloss.NewStyle().Width(w).Render(lipgloss.JoinVertical(
		lipgloss.Left,
		field(lhLabel["performance"], fmt.Sprintf("%.2f", v.perf), lhWidth),
		field(lhLabel["accessibility"], fmt.Sprintf("%.2f", v.a11y), lhWidth),
		field(lhLabel["bestPractices"], fmt.Sprintf("%.2f", v.bp), lhWidth),
		field(lhLabel["seo"], fmt.Sprintf("%.2f", v.seo), lhWidth),
		field(lhLabel["agenticBrowsing"], fmt.Sprintf("%.2f", v.agentic), lhWidth),
	))
}

func (v ReportsView) renderGenericInfo(w int) string {
	genericWidth := maxLabelWidth(slices.Collect(maps.Values(genericLabel)))

	lh := v.lhVersion
	if lh == "" {
		lh = lipgloss.NewStyle().Foreground(styles.Error).Render("Not installed")
	}

	chrome := v.chromeVersion
	if chrome == "" {
		chrome = lipgloss.NewStyle().Foreground(styles.Error).Render("Not installed")
	}

	return lipgloss.NewStyle().Width(w).Render(lipgloss.JoinVertical(
		lipgloss.Left,
		field(genericLabel["chromeVersion"], chrome, genericWidth),
		field(genericLabel["lighthouseVersion"], lh, genericWidth),
	))
}

func field(label, value string, width int) string {
	return lipgloss.JoinHorizontal(lipgloss.Left, styles.LabelStyles.Width(width).Render(label), styles.ValueStyles.Render(value))
}

func (v *ReportsView) calculateTableHeight() {
	headerHeight := 0
	border := 2

	if v.visibleHeader {
		headerHeight = lipgloss.Height(v.renderHeader())
	}

	v.expandableTable.SetWidth(v.height - border - headerHeight)
}

// SetSize sets size of report list view instance.
func (v *ReportsView) SetSize(w, h int) {
	v.width = w
	v.height = h

	border := 2
	innerW := w - border
	v.expandableTable.SetWidth(innerW)
	v.help.SetWidth(innerW)
	v.updateTableHeaders(innerW)
	v.calculateTableHeight()
}

func (v *ReportsView) selectReport() (*ReportsView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row == nil {
		return v, nil
	}

	if !row.IsChild {
		return v, nil
	}

	id, err := uuid.Parse(row.Child.ID)

	if err != nil {
		return v, ThrowError(err)
	}

	return v, func() tea.Msg {
		return ReportSelectedMsg{ID: id}
	}
}

func (v *ReportsView) deleteRow() (*ReportsView, tea.Cmd) {
	row := v.expandableTable.Selected()

	if row == nil {
		return v, nil
	}

	if row.IsChild {
		id, err := uuid.Parse(row.Child.ID)

		if err != nil {
			return v, ThrowError(fmt.Errorf("row child id parsing: %w", err))
		}

		return v, v.deleteReportCmd(row.Parent.ID, id)
	}

	hostname := row.Parent.ID
	summaries := v.grouped[hostname]
	ids := []uuid.UUID{}

	for _, s := range summaries {
		ids = append(ids, s.ID)
	}

	v.calculateLhStats()
	return v, v.deleteHostname(hostname, ids)
}

// Help returns audit view help view of reports view keybinds.
func (v ReportsView) Help() string {
	return v.help.View(reportsViewKeys)
}

// GetLighthouseVersion creates goroutine to fetch lighthouse version.
func GetLighthouseVersion() tea.Cmd {
	cmd := context.Background()

	return func() tea.Msg {
		data, _ := exec.CommandContext(cmd, "lighthouse", versionFlag).Output()

		return LighthouseVersionMsg{
			version: string(data),
		}
	}
}

// GetChromeVersion creates goroutine to fetch chrome version.
func GetChromeVersion() tea.Cmd {
	cmd := context.Background()

	return func() tea.Msg {
		ver, _ := chromeVersion(cmd)

		return ChromeVersionMsg{
			version: ver,
		}
	}
}

func chromeVersion(ctx context.Context) (string, error) {
	var cmds [][]string

	switch runtime.GOOS {
	case "windows":
		for _, root := range []string{"HKCU", "HKLM", `HKLM\Software\WOW6432Node`} {
			key := root + `\Software\Google\Chrome\BLBeacon`
			if root == `HKLM\Software\WOW6432Node` {
				key = root + `\Google\Chrome\BLBeacon`
			}
			cmds = append(cmds, []string{"reg", "query", key, "/v", "version"})
		}
	case "darwin":
		cmds = [][]string{{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", versionFlag}}
	default: // Linux
		cmds = [][]string{
			{"google-chrome", versionFlag},
			{"google-chrome-stable", versionFlag},
			{"chromium", versionFlag},
			{"chromium-browser", versionFlag},
		}
	}

	re := regexp.MustCompile(`\d+\.\d+\.\d+\.\d+`)
	for _, c := range cmds {
		out, err := exec.CommandContext(ctx, c[0], c[1:]...).Output() // #nosec G204 //nolint:gosec -- commands and args are hardcoded above
		if err != nil {
			continue
		}
		if v := re.FindString(string(out)); v != "" {
			return v, nil
		}
	}
	return "", fmt.Errorf("chrome not found")
}

// func timeAgo(t time.Time) string {
// 	d := time.Since(t)
// 	switch {
// 	case d < time.Minute:
// 		return "just now"
// 	case d < time.Hour:
// 		return fmt.Sprintf("%d min ago", int(d.Minutes()))
// 	case d < 24*time.Hour:
// 		return fmt.Sprintf("%d hr ago", int(d.Hours()))
// 	case d < 7*24*time.Hour:
// 		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
// 	default:
// 		return t.Format("Jan 2, 2006")
// 	}
// }
