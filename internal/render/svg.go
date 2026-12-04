package render

import (
	"fmt"
	"html"
	"strings"
	"time"
)

type Entry struct {
	IP        string
	UserAgent string
	Timestamp time.Time
}

type Data struct {
	Theme      string // "dark" или "light"
	Uptime     time.Duration
	MemBytes   uint64
	TotalPings int64
	Visitors   []Entry
}

type palette struct {
	bg       string
	headerBg string
	tabBg    string
	border   string
	text     string
	dim      string
	psBlue   string
	cmd      string
	param    string
	ip       string
	online   string
}

func themePalette(theme string) palette {
	if strings.EqualFold(theme, "light") {
		return palette{
			bg:       "#ffffff",
			headerBg: "#e8e8e8",
			tabBg:    "#ffffff",
			border:   "#d0d7de",
			text:     "#1f2328",
			dim:      "#57606a",
			psBlue:   "#005a9e",
			cmd:      "#795e26",
			param:    "#57606a",
			ip:       "#0969da",
			online:   "#1a7f37",
		}
	}
	return palette{
		bg:       "#0c0c0c",
		headerBg: "#1f1f1f",
		tabBg:    "#0c0c0c",
		border:   "#333333",
		text:     "#cccccc",
		dim:      "#767676",
		psBlue:   "#3b82f6",
		cmd:      "#f9f1a5",
		param:    "#8b949e",
		ip:       "#61d6d6",
		online:   "#16c60c",
	}
}

// TerminalSVG рендерит минималистичный SVG в стиле Windows Terminal (PowerShell).
func TerminalSVG(d Data) string {
	p := themePalette(d.Theme)

	const (
		width    = 680
		maxRows  = 5
		rowStep  = 24
		firstRow = 104
	)

	visitors := d.Visitors
	if len(visitors) > maxRows {
		visitors = visitors[:maxRows]
	}

	visibleRows := len(visitors)
	if visibleRows == 0 {
		visibleRows = 1
	}
	footerY := firstRow + visibleRows*rowStep + 18
	height := footerY + 24

	telemetry := fmt.Sprintf("ONLINE · up %s · %s", formatDuration(d.Uptime), formatBytes(d.MemBytes))

	var b strings.Builder
	b.Grow(2400)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
  <style>
    .mono { font-family: "Cascadia Code", Consolas, ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 13px; fill: %s; }
    .ui { font-family: "Segoe UI", -apple-system, BlinkMacSystemFont, sans-serif; font-size: 12px; fill: %s; }
    .dim { fill: %s; }
    .ps { fill: %s; font-weight: 600; }
    .cmd { fill: %s; }
    .param { fill: %s; }
    .ip { fill: %s; }
    .small { font-size: 11.5px; }
    .pulse { fill: %s; animation: pulse 2.2s ease-in-out infinite; }
    .cursor { fill: %s; animation: blink 1s step-end infinite; }
    @keyframes pulse { 0%%, 100%% { opacity: 1; } 50%% { opacity: 0.35; } }
    @keyframes blink { 50%% { opacity: 0; } }
  </style>

  <!-- Рамка и фон окна -->
  <rect x="0.5" y="0.5" width="%d" height="%d" rx="8" fill="%s" stroke="%s" />
  <path d="M1 8.5 A7.5 7.5 0 0 1 8.5 1 L%d 1 A7.5 7.5 0 0 1 %d 8.5 L%d 36 L1 36 Z" fill="%s" />

  <!-- Активная вкладка PowerShell -->
  <path d="M10 36 L10 12 A6 6 0 0 1 16 6 L194 6 A6 6 0 0 1 200 12 L200 36 Z" fill="%s" />
  <rect x="20" y="14" width="16" height="13" rx="2" fill="%s" />
  <text x="23" y="24" class="mono" style="font-size:9.5px; fill:#ffffff; font-weight:700;">&gt;_</text>
  <text x="44" y="25" class="ui">PowerShell 7</text>
  <text x="184" y="25" class="ui dim">×</text>

  <!-- Телеметрия в шапке -->
  <circle cx="388" cy="21" r="3.5" class="pulse" />
  <text x="582" y="25" text-anchor="end" class="mono small dim">%s</text>

  <!-- Кнопки управления окном Windows -->
  <line x1="604" y1="21" x2="614" y2="21" stroke="%s" stroke-width="1.2" />
  <rect x="628" y="16" width="9" height="9" fill="none" stroke="%s" stroke-width="1.2" />
  <path d="M651 16 L660 25 M660 16 L651 25" stroke="%s" stroke-width="1.2" />

  <!-- Команда PowerShell -->
  <text x="20" y="68" class="mono">
    <tspan class="ps">PS C:\zeotq&gt;</tspan> <tspan class="cmd">Get-Visitors</tspan> <tspan class="param">-Tail %d</tspan>
  </text>
`,
		width, height, width, height,
		p.text, p.text, p.dim, p.psBlue, p.cmd, p.param, p.ip, p.online, p.text,
		width-1, height-1, p.bg, p.border,
		width-8, width-1, width-1, p.headerBg,
		p.tabBg, p.psBlue,
		html.EscapeString(telemetry),
		p.dim, p.dim, p.dim,
		maxRows,
	)

	if len(visitors) == 0 {
		fmt.Fprintf(&b, `  <text x="20" y="%d" class="mono dim">waiting for first ping...</text>
`, firstRow)
	} else {
		for i, v := range visitors {
			y := firstRow + i*rowStep
			ts := v.Timestamp.UTC().Format("15:04 UTC")
			ip := html.EscapeString(v.IP)
			agent := html.EscapeString(truncate(v.UserAgent, 36))

			fmt.Fprintf(&b, `  <text x="20" y="%d" class="mono"><tspan class="dim">%s</tspan>  hello, <tspan class="ip">%s</tspan> <tspan class="dim">(%s)</tspan></text>
`, y, ts, ip, agent)
		}
	}

	fmt.Fprintf(&b, `  <line x1="20" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-dasharray="3 3" />
  <text x="20" y="%d" class="mono small">
    <tspan class="ps">PS C:\zeotq&gt;</tspan> <tspan class="dim"># total pings: %d</tspan>
  </text>
  <rect x="242" y="%d" width="7" height="13" class="cursor" />
</svg>
`, footerY-18, width-20, footerY-18, p.border, footerY, d.TotalPings, footerY-11)

	return b.String()
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "<1m"
	}
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute

	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}

func formatBytes(b uint64) string {
	mb := float64(b) / (1024 * 1024)
	if mb < 0.1 {
		return fmt.Sprintf("%d KB", b/1024)
	}
	return fmt.Sprintf("%.1f MB", mb)
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-3]) + "..."
}
