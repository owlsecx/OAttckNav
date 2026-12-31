package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// INTERACTIVE MODULES
// ═══════════════════════════════════════════════════════════════

var lastLayer *navLayer

func moduleSearch(ctx context.Context) {
	printHeader("Search Techniques & Groups")
	section("Query")
	q := askRequired("Keyword, technique ID or group name")
	ts := searchTechniques(q)
	gs := searchGroups(q)
	r := newReport("ATT&CK Search", q)
	r.AddHL("Technique matches", strconv.Itoa(len(ts)))
	r.AddHL("Group matches", strconv.Itoa(len(gs)))
	var rows [][]string
	for i, t := range ts {
		if i >= CFG.Rows {
			break
		}
		rows = append(rows, []string{t.ID, trunc(t.Name, 44), tacticTitle(firstOr(t.Tactics, ""))})
	}
	r.SetTable([]string{"Technique", "Name", "Tactic"}, rows)
	if len(gs) > 0 {
		var gr [][]string
		for i, g := range gs {
			if i >= 30 {
				break
			}
			gr = append(gr, []string{g.ID, g.Name, trunc(strings.Join(g.Aliases, ", "), 50)})
		}
		r.Body = "Groups:\n" + renderMini([]string{"ID", "Name", "Aliases"}, gr)
	}
	finishReport(r)
}

func renderMini(hdr []string, rows [][]string) string {
	var b strings.Builder
	for _, row := range rows {
		b.WriteString("  " + strings.Join(row, "  ·  ") + "\n")
	}
	return b.String()
}

func firstOr(s []string, d string) string {
	if len(s) > 0 {
		return s[0]
	}
	return d
}

func moduleTechnique(ctx context.Context) {
	printHeader("Technique Lookup")
	section("Input")
	id := askRequired("Technique ID (e.g. T1059.001)")
	t, ok := lookupTechnique(id)
	if !ok {
		matches := searchTechniques(id)
		if len(matches) == 0 {
			handleErr(fmt.Errorf("no technique matches %q", id))
			return
		}
		t = matches[0]
		infoMsg("Closest match: " + t.ID + " " + t.Name)
	}
	finishReport(techniqueReport(t))
}

func moduleGroup(ctx context.Context) {
	printHeader("Threat Group Lookup")
	section("Input")
	q := askRequired("Group ID, name or alias (e.g. G0016, APT29, Cozy Bear)")
	g, ok := lookupGroup(q)
	if !ok {
		matches := searchGroups(q)
		if len(matches) == 0 {
			handleErr(fmt.Errorf("no group matches %q", q))
			return
		}
		g = matches[0]
		infoMsg("Closest match: " + g.ID + " " + g.Name)
	}
	finishReport(groupReport(g))
	if askYN("Export "+g.Name+"'s TTPs as a Navigator layer?", false) {
		saveLayer(layerFromGroup(g), "attack_"+g.ID+".json")
	}
}

func buildLayerInteractive() *navLayer {
	section("Build a layer from")
	ch := menuChoice([][2]string{
		{"1", "A threat group's TTPs"},
		{"2", "A platform (Windows, Linux, macOS…)"},
		{"3", "A list of technique IDs"},
		{"4", "A keyword search"},
		{"5", "Technique prevalence (all groups)"},
		{"6", "Load an existing layer file"},
	}, "Choose")
	switch ch {
	case "1":
		q := askRequired("Group ID / name")
		g, ok := lookupGroup(q)
		if !ok {
			errMsg("Unknown group.")
			return nil
		}
		return layerFromGroup(g)
	case "2":
		return layerFromPlatform(askDefault("Platform", "Windows"))
	case "3":
		ids := regexp.MustCompile(`[,\s]+`).Split(askRequired("Technique IDs"), -1)
		l, unknown := layerFromIDs(ids, "Custom layer")
		if len(unknown) > 0 {
			warnMsg("Unknown IDs skipped: " + strings.Join(unknown, ", "))
		}
		return l
	case "4":
		return layerFromSearch(askRequired("Keyword"))
	case "5":
		return prevalenceLayer()
	case "6":
		l, err := loadLayer(askFile("Layer JSON path"))
		if !handleErr(err) {
			return nil
		}
		return l
	}
	return nil
}

func moduleLayer(ctx context.Context) {
	printHeader("Build a Navigator Layer")
	l := buildLayerInteractive()
	if l == nil {
		return
	}
	lastLayer = l
	r := newReport("ATT&CK Layer", l.Name)
	r.AddHL("Techniques", strconv.Itoa(len(l.Techniques)))
	cov := computeCoverage(l)
	r.Add("Base coverage", fmt.Sprintf("%.1f%%", cov.Percent))
	var rows [][]string
	for i, t := range l.Techniques {
		if i >= CFG.Rows {
			break
		}
		rows = append(rows, []string{t.TechniqueID, techName(t.TechniqueID), fmt.Sprintf("%.0f", t.Score)})
	}
	r.SetTable([]string{"Technique", "Name", "Score"}, rows)
	r.Print()
	r.SkipPrint = true
	fmt.Println()
	saveLayer(l, "attack_layer.json")
	logResult(r.Test, l.Name, strconv.Itoa(len(l.Techniques))+" techniques")
}

func moduleCoverage(ctx context.Context) {
	printHeader("Coverage Analysis")
	hintMsg("Load a Navigator layer that marks what you detect/mitigate.")
	section("Input")
	l, err := loadLayer(askFile("Your coverage layer (.json)"))
	if !handleErr(err) {
		return
	}
	lastLayer = l
	finishReport(coverageReport(l, l.Name))
}

func moduleVsGroup(ctx context.Context) {
	printHeader("Coverage vs a Threat Group")
	section("Input")
	var l *navLayer
	if lastLayer != nil && askYN("Use the last layer ("+lastLayer.Name+")?", true) {
		l = lastLayer
	} else {
		var err error
		l, err = loadLayer(askFile("Your coverage layer (.json)"))
		if !handleErr(err) {
			return
		}
		lastLayer = l
	}
	g, ok := lookupGroup(askRequired("Group ID / name"))
	if !ok {
		handleErr(errors.New("unknown group"))
		return
	}
	r := coverageVsGroup(l, g)
	finishReport(r)
	if askYN("Export the gap (uncovered TTPs) as a layer?", false) {
		gap := newLayer("Gap vs "+g.Name, "techniques of "+g.Name+" not in your coverage")
		have := l.ids()
		for _, id := range g.Techs {
			if !have[id] && !have[baseTechniqueID(id)] {
				gap.set(id, 100, "#ff0000", techName(id))
			}
		}
		saveLayer(gap, "gap_"+g.ID+".json")
	}
}

func moduleMatrix(ctx context.Context) {
	printHeader("Matrix / Heatmap")
	var l *navLayer
	if lastLayer != nil && askYN("Use the last layer ("+lastLayer.Name+")?", true) {
		l = lastLayer
	} else {
		section("Input")
		b := buildLayerInteractive()
		if b == nil {
			return
		}
		l = b
		lastLayer = l
	}
	r := matrixReport(l, l.Name)
	r.Print()
	r.SkipPrint = true
	finishReport(r)
}

func moduleDiff(ctx context.Context) {
	printHeader("Compare / Diff Two Layers")
	section("Input")
	a, err := loadLayer(askFile("Layer A (.json)"))
	if !handleErr(err) {
		return
	}
	b, err := loadLayer(askFile("Layer B (.json)"))
	if !handleErr(err) {
		return
	}
	section("Action")
	if menuChoice([][2]string{{"1", "Diff (added / removed / changed)"}, {"2", "Merge into one layer"}}, "Choose") == "2" {
		m := mergeLayers(a, b)
		lastLayer = m
		okMsg(fmt.Sprintf("Merged → %d techniques.", len(m.Techniques)))
		saveLayer(m, "merged_layer.json")
		return
	}
	finishReport(diffReport(a, b, a.Name, b.Name))
}

func modulePrevalence(ctx context.Context) {
	printHeader("Technique Prevalence Across Groups")
	finishReport(prevalenceReport())
}

func moduleKB(ctx context.Context) {
	printHeader("Knowledge Base")
	r := newReport("ATT&CK Knowledge Base", CFG.Domain)
	r.Add("Domain", CFG.Domain)
	r.AddHL("Techniques", strconv.Itoa(len(techniques)))
	r.Add("Base techniques", strconv.Itoa(countBaseTechniques()))
	r.Add("Sub-techniques", strconv.Itoa(len(techniques)-countBaseTechniques()))
	r.Add("Tactics", strconv.Itoa(len(tacticOrder)))
	r.AddHL("Threat groups", strconv.Itoa(len(threatGroups)))
	var rows [][]string
	for _, tc := range tacticOrder {
		rows = append(rows, []string{tacticTitle(tc), strconv.Itoa(len(techByTactic[tc]))})
	}
	r.SetTable([]string{"Tactic", "Techniques"}, rows)
	finishReport(r)
}

var menuItems []menuItem

func init() {
	menuItems = []menuItem{
		{"1", cGreen, "Search", "Find techniques and groups", moduleSearch},
		{"2", cGreen, "Technique Lookup", "Detail for one technique ID", moduleTechnique},
		{"3", cGreen, "Threat Group", "A group's TTPs → layer", moduleGroup},
		{"4", cCyan, "Build Layer", "Group / platform / IDs / search", moduleLayer},
		{"5", cCyan, "Coverage", "Grade a coverage layer by tactic", moduleCoverage},
		{"6", cCyan, "Coverage vs Group", "Gaps against a specific adversary", moduleVsGroup},
		{"7", cMagenta, "Matrix / Heatmap", "ASCII tactic matrix of a layer", moduleMatrix},
		{"8", cMagenta, "Diff / Merge Layers", "Compare or combine two layers", moduleDiff},
		{"9", cMagenta, "Technique Prevalence", "Most-used techniques across groups", modulePrevalence},
		{"K", cOrange, "Knowledge Base", "Dataset stats", moduleKB},
		{"S", cYellow, "Settings", "Rows", moduleSettings},
		{"H", cYellow, "History", "View & search past operations", showHistory},
		{"?", cBlue, "Help", "Usage guide", showHelp},
		{"X", cRed, "Exit", "", nil},
	}
}

func toolHelp(h helpBox) {
	h.Hdr("WHAT IT DOES")
	h.Rows(fmt.Sprintf("Offline ATT&CK Enterprise: %d techniques, %d groups, %d tactics.", len(techniques), len(threatGroups), len(tacticOrder)),
		"Builds and grades ATT&CK Navigator layers (v4.5 JSON) without internet.",
		"Open exported layers at mitre-attack.github.io/attack-navigator.")
	h.End()
	h.Hdr("CLI USAGE  (scripting)")
	h.Rows("OAttckNav --help",
		"OAttckNav --technique T1059.001        OAttckNav --group APT29",
		"OAttckNav --search credential --json",
		"OAttckNav --group G0016 --layer apt29.json   (export a layer)",
		"OAttckNav --coverage mycov.json        (grade coverage)",
		"OAttckNav --coverage mycov.json --vs APT29   (gaps vs a group, exit 3)",
		"OAttckNav --diff a.json b.json         OAttckNav --prevalence",
		"OAttckNav --prevalence --layer top.json   OAttckNav --kb")
	h.End()
}
