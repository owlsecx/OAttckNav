// ============================================================
//
//	              OAttckNav — MITRE ATT&CK Navigator
//	  Search | Technique | Group | Layer | Coverage | Diff
//	     Prevalence | Heatmap | Matrix | Export (Navigator)
//
//	Author  : khaled.s.haddad
//	Website : owlsec.org
//	Version : 2.0.0  — Professional Edition
//	License : GPL-3.0
//	Go      : 1.21+  (standard library only)
//	Data    : ATT&CK Enterprise — 706 techniques, 174 groups
//
//	Changelog v1.0
//	─────────────────────────────────────────────────────────
//	[NEW]  OWL Professional UI: cyan/magenta palette, ANSI
//	       Shadow banner, ◈ headers, ┌─ sections, help screen
//	[NEW]  Technique & group search / lookup across the dataset
//	[NEW]  Build a Navigator layer from a threat group, a platform,
//	       a technique-ID list or a keyword — export as official
//	       ATT&CK Navigator v4.5 layer JSON
//	[NEW]  Coverage scoring of a layer (per tactic + base-technique
//	       percentage) with a grade and gap findings
//	[NEW]  Compare your coverage to a threat group's TTPs; see the
//	       techniques the group uses that you do not cover
//	[NEW]  Layer merge and diff (added / removed / changed)
//	[NEW]  Technique prevalence across all 174 groups ("top TTPs")
//	[NEW]  ASCII tactic matrix / heatmap of a layer
//	[NEW]  Reports: TXT/JSON/Markdown/CSV + Navigator layer JSON,
//	       clipboard, history, settings; full CLI mode
//
// ============================================================
package main

import (
	"path/filepath"
	"strconv"
)

const (
	appName    = "OAttckNav"
	appVersion = "2.0.0"
	appAuthor  = "khaled.s.haddad"
	appWebsite = "owlsec.org"
	appTagline = "MITRE ATT&CK Navigator & Coverage"
	appModules = "Search │ Technique │ Group │ Layer │ Coverage │ Diff │ Matrix"
	bannerWord = "OATTCK"
)

type Config struct {
	Domain     string `json:"domain"`
	Rows       int    `json:"table_rows"`
	SaveDir    string `json:"save_dir"`
	Clipboard  bool   `json:"clipboard"`
	MaxHistory int    `json:"max_history"`
	UTC        bool   `json:"utc_timestamps"`
}

func defaultConfig() Config {
	return Config{Domain: "enterprise-attack", Rows: 60, SaveDir: filepath.Join(homeDir, "Documents"), Clipboard: true, MaxHistory: 500}
}

func (c *Config) sanitize() { c.Rows = max(10, min(c.Rows, 2000)) }

func toolSettings() []setting {
	return []setting{
		{"Rows in tables", func() string { return strconv.Itoa(CFG.Rows) }, func() {
			CFG.Rows = askInt("Rows in tables", CFG.Rows, 10, 2000)
		}},
	}
}
