package exporter

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"log"
	"text/template"

	"github.com/pedroppinheiro/fwf/yamlconfig"
)

var (
	htmlTemplate = `<!doctype html>
<html lang="en">
	<head>
		<meta charset="utf-8">
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<meta name="color-scheme" content="light dark">
		<title>Fixed-width file preview</title>
		<style>
			:root { color-scheme: dark; --page: #080b12; --surface: #111722; --surface-raised: #171f2d; --ink: #edf4f7; --muted: #8798a5; --line: #263441; --accent: #62e6c2; --accent-soft: #153b3b; --highlight: #ffe28a; }
			* { box-sizing: border-box; }
			body {
				min-height: 100vh;
				margin: 0;
				padding: 0;
				background: radial-gradient(circle at 8% 0%, #15323a 0, transparent 34%), var(--page);
				color: var(--ink);
				font: 15px/1.5 Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
			}
			main { width: 100%; min-height: 100vh; margin: 0 auto; display: flex; flex-direction: column; }
			header { margin: 0; padding: 18px clamp(16px, 3vw, 44px); border-bottom: 1px solid var(--line); background: rgba(8, 11, 18, .72); }
			.eyebrow { display: flex; align-items: center; gap: 8px; margin: 0 0 7px; color: var(--accent); font: 700 10px/1.2 "SFMono-Regular", Consolas, monospace; letter-spacing: .16em; text-transform: uppercase; }
			.eyebrow::before { width: 7px; height: 7px; border-radius: 50%; background: var(--accent); box-shadow: 0 0 12px var(--accent); content: ""; }
			h1 { margin: 0; color: var(--ink); font-size: clamp(22px, 3vw, 32px); letter-spacing: -.035em; line-height: 1.15; }
			.subtitle { margin: 8px 0 0; color: var(--muted); }
			.panel { flex: 1; min-height: 0; overflow: visible; background: var(--surface); }
			.panel-heading { position: relative; z-index: 1; display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px clamp(16px, 3vw, 44px); border-bottom: 1px solid var(--line); background: var(--surface-raised); }
			.panel-heading strong { color: var(--accent); font: 700 12px/1.2 "SFMono-Regular", Consolas, monospace; letter-spacing: .08em; text-transform: uppercase; }
			.hint { color: var(--muted); font-size: 12px; }
			pre { position: relative; z-index: 2; max-height: calc(100vh - 150px); margin: 0; padding: 18px 0 30px; overflow: visible; counter-reset: line; font: 14px/2.35 "SFMono-Regular", Consolas, "Liberation Mono", monospace; tab-size: 4; }
			pre > span { display: block; min-width: max-content; padding: 0 clamp(16px, 3vw, 44px) 0 0; white-space: pre; transition: background .15s ease; }
			pre > span:nth-child(even) { background: rgba(255, 255, 255, .018); }
			pre > span:hover { background: rgba(98, 230, 194, .08); }
			pre > span::before { display: inline-block; width: 70px; margin-right: 20px; padding-right: 18px; border-right: 1px solid var(--line); color: #526874; content: counter(line, decimal-leading-zero); counter-increment: line; text-align: right; user-select: none; }
			.tooltip { position: relative; display: inline-block; border-radius: 4px; box-shadow: 0 0 0 1px color-mix(in srgb, currentColor 24%, transparent), 0 3px 12px color-mix(in srgb, currentColor 14%, transparent); font-weight: 800; cursor: help; }
			/* The field order resets for each record line. Six colors make adjacent fields distinct. */
			.tooltip:nth-of-type(1) { background: #62e6c2; color: #06221d; }
			.tooltip:nth-of-type(2) { background: #ff9f8f; color: #35130e; }
			.tooltip:nth-of-type(3) { background: #9db7ff; color: #101d43; }
			.tooltip:nth-of-type(4) { background: #f3c969; color: #302205; }
			.tooltip:nth-of-type(5) { background: #d9a7ff; color: #28113d; }
			.tooltip:nth-of-type(6) { background: #7de0e8; color: #062d32; }
			.tooltip:hover, .tooltip:focus-within { filter: brightness(1.14) saturate(1.08); box-shadow: 0 0 0 2px color-mix(in srgb, currentColor 28%, transparent), 0 4px 16px color-mix(in srgb, currentColor 18%, transparent); }
			.tooltip .tooltiptext { position: fixed; z-index: 1000; bottom: 20px; left: 50%; visibility: hidden; width: max-content; max-width: min(420px, calc(100vw - 32px)); padding: 10px 16px; transform: translate(-50%, 8px); border: 1px solid rgba(255,255,255,.12); border-radius: 10px; background: #20263a; box-shadow: 0 8px 24px rgba(18, 25, 45, .28); color: #fff; font: 600 13px/1.4 Inter, ui-sans-serif, system-ui, sans-serif; opacity: 0; pointer-events: none; transition: opacity .16s ease, transform .16s ease; white-space: normal; }
			.tooltip .tooltiptext::before { content: "FIELD NAME"; display: block; margin-bottom: 3px; color: var(--accent); font: 700 9px/1.4 Inter, ui-sans-serif, system-ui, sans-serif; letter-spacing: .12em; }
			.tooltip:hover .tooltiptext, .tooltip:focus-within .tooltiptext { visibility: visible; transform: translate(-50%, -30%); opacity: 1; }
			@media (max-width: 600px) { .panel-heading { align-items: flex-start; flex-direction: column; gap: 2px; } pre { max-height: calc(100vh - 140px); font-size: 12px; } pre > span::before { width: 48px; margin-right: 12px; padding-right: 10px; } }
			@media (prefers-reduced-motion: reduce) { *, *::before, *::after { scroll-behavior: auto !important; transition-duration: .01ms !important; } }
		</style>
	</head>
	<body>
		<main>
			<header><p class="eyebrow">Data inspection</p><h1>Fixed-width file preview</h1><p class="subtitle">Hover over a highlighted field to see its name.</p></header>
			<section class="panel" aria-label="Fixed-width records">
				<div class="panel-heading"><strong>File contents</strong><span class="hint">{{len .}} characters · highlighted fields show tooltips</span></div>
				<pre>{{.}}</pre>
			</section>
		</main>
	</body>
</html>`
)

// HTMLExporter is an implementation of the Exporter interface,
// in which is responsible to mark and export a string to its html visualization
type HTMLExporter struct {
	htmlTemplate    string
	defaultFileName string
}

// GetHTMLExporter returns the initialized HTMLExporter with its custom template and marker
func GetHTMLExporter() HTMLExporter {
	return HTMLExporter{htmlTemplate, "index.html"}
}

// ObtainInitialMarker returns a string corresponding to the initial field marker.
// A given field may be used to get more information
func (exporter HTMLExporter) ObtainInitialMarker(field yamlconfig.Field) string {
	return "<div class='tooltip'>"
}

// ObtainEndMarker returns a string corresponding to the end field marker.
// A given field may be used to get more information
func (exporter HTMLExporter) ObtainEndMarker(field yamlconfig.Field) string {
	return fmt.Sprintf("<span class='tooltiptext'>%v</span></div>", field.Name)
}

// MarkRecordsOnString goes through all the given records and marks a given string based on the records's fields.
// It returns the marked string
func (exporter HTMLExporter) MarkRecordsOnString(records []yamlconfig.Record, s string) string {
	var markedString string
	record, isRecordFound := yamlconfig.FindFirstRecordThatMatchesString(records, s)

	if isRecordFound {
		markedString += "<span>"
		markedString += yamlconfig.ApplyMarkerToFieldsOnString(exporter, record.Fields, s)
		markedString += "</span>"
	} else {
		markedString += "<span>"
		markedString += ""
		markedString += s
		markedString += "</span>"
	}

	return markedString
}

// ExportVisualization will take a given string and will use it on a HTML template to make it better to visualize the end result on a browser
func (exporter HTMLExporter) ExportVisualization(s string) string {
	t, err := template.New("customTemplate").Parse(exporter.htmlTemplate)
	if err != nil {
		log.Fatal(err)
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, s)
	if err != nil {
		log.Fatal(err)
	}

	return buf.String()
}

// SaveToFile saves a given string to a given path
func (exporter HTMLExporter) SaveToFile(s string, path string) (generatedFilePath string, err error) {
	generatedFilePath = path + exporter.defaultFileName
	err = ioutil.WriteFile(generatedFilePath, []byte(s), 0777)
	return
}
