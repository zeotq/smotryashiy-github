package render

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func assertValidXML(t *testing.T, svg string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("generated SVG is not valid XML: %v\nSVG:\n%s", err, svg)
		}
	}
}

func TestTerminalSVG_ValidXMLAndEscaping(t *testing.T) {
	svg := TerminalSVG(Data{
		Theme:      "dark",
		Uptime:     26*time.Hour + 15*time.Minute,
		MemBytes:   4_500_000,
		TotalPings: 42,
		Visitors: []Entry{
			{
				IP:        "95.165.12.***",
				UserAgent: `Chrome & <script>"alert"</script>`,
				Timestamp: time.Date(2026, 12, 4, 21, 44, 0, 0, time.UTC),
			},
		},
	})

	assertValidXML(t, svg)

	if strings.Contains(svg, "<script>") {
		t.Fatal("raw <script> tag leaked into SVG")
	}
	if !strings.Contains(svg, "up 1d 2h") {
		t.Error("expected formatted uptime 'up 1d 2h'")
	}
	if !strings.Contains(svg, "95.165.12.***") {
		t.Error("expected masked IP in SVG")
	}
	if !strings.Contains(svg, "#0c0c0c") {
		t.Error("expected dark theme background color")
	}
}

func TestTerminalSVG_LightThemeAndEmptyState(t *testing.T) {
	svg := TerminalSVG(Data{
		Theme:      "light",
		Uptime:     30 * time.Second,
		MemBytes:   512 * 1024,
		TotalPings: 0,
	})

	assertValidXML(t, svg)

	if !strings.Contains(svg, "#ffffff") {
		t.Error("expected light theme background color")
	}
	if !strings.Contains(svg, "waiting for first ping...") {
		t.Error("expected empty state placeholder")
	}
	if !strings.Contains(svg, "up &lt;1m") {
		t.Error("expected escaped '<1m' uptime")
	}
}
