package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// GROUP OVERLAP / PREVALENCE
// ═══════════════════════════════════════════════════════════════

func coverageVsGroup(l *navLayer, g threatGroup) *Report {
	have := l.ids()
	r := newReport("Coverage vs "+g.Name, g.ID)
	covered, missing := 0, []string{}
	var rows [][]string
	for _, id := range g.Techs {
		base := baseTechniqueID(id)
		ok := have[id] || have[base]
		if ok {
			covered++
		} else {
			missing = append(missing, id)
		}
		name := id
		if t, found := lookupTechnique(id); found {
			name = t.Name
		}
		mark := color("✘ gap", cRed)
		if ok {
			mark = color("✔ covered", cGreen)
		}
		if len(rows) < CFG.Rows {
			rows = append(rows, []string{id, trunc(name, 40), mark})
		}
	}
	pct := 0.0
	if len(g.Techs) > 0 {
		pct = float64(covered) / float64(len(g.Techs)) * 100
	}
	r.Grade = coverageGrade(pct)
	r.AddHL("Group coverage", fmt.Sprintf("%.1f%% of %s TTPs (%d/%d)", pct, g.Name, covered, len(g.Techs)))
	r.Add("Aliases", strings.Join(g.Aliases, ", "))
	if len(missing) > 0 {
		r.AddFinding(Finding{ID: "GRP-GAP", Severity: sevForGap(pct), Title: fmt.Sprintf("%d of %s's techniques are not covered", len(missing), g.Name),
			Subject: g.ID, Evidence: trunc(strings.Join(missing, ", "), 160), ATTCK: missing[:min(len(missing), 8)],
			Remediation: "Prioritise detections for these techniques to defend against " + g.Name + "."})
	} else {
		r.AddFinding(Finding{Severity: SevInfo, Title: "All of " + g.Name + "'s known techniques are covered", Subject: g.ID})
	}
	r.SetTable([]string{"Technique", "Name", "Status"}, rows)
	return r
}

func sevForGap(pct float64) string {
	switch {
	case pct < 25:
		return SevHigh
	case pct < 60:
		return SevMedium
	}
	return SevLow
}

func prevalenceReport() *Report {
	r := newReport("Technique Prevalence", fmt.Sprintf("%d groups", len(threatGroups)))
	count := map[string]int{}
	for _, g := range threatGroups {
		seen := map[string]bool{}
		for _, id := range g.Techs {
			b := baseTechniqueID(id)
			if !seen[b] {
				seen[b] = true
				count[b]++
			}
		}
	}
	type tc struct {
		id string
		n  int
	}
	var list []tc
	for id, n := range count {
		list = append(list, tc{id, n})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].n != list[j].n {
			return list[i].n > list[j].n
		}
		return list[i].id < list[j].id
	})
	r.AddHL("Techniques used", strconv.Itoa(len(list)))
	var rows [][]string
	peak := 1
	if len(list) > 0 {
		peak = list[0].n
	}
	for i, t := range list {
		if i >= CFG.Rows {
			break
		}
		name := t.id
		if tt, ok := lookupTechnique(t.id); ok {
			name = tt.Name
		}
		rows = append(rows, []string{t.id, trunc(name, 38), strconv.Itoa(t.n), hbar(float64(t.n)/float64(peak), 22, cCyan)})
	}
	r.SetTable([]string{"Technique", "Name", "Groups", ""}, rows)
	r.Note("How many of the 174 tracked groups use each technique. The top rows are the highest-value detections to build first.")
	return r
}

func prevalenceLayer() *navLayer {
	l := newLayer("Technique Prevalence", "coloured by how many groups use each technique")
	count := map[string]int{}
	peak := 0
	for _, g := range threatGroups {
		for _, id := range g.Techs {
			count[id]++
			peak = max(peak, count[id])
		}
	}
	for id, n := range count {
		l.set(id, math.Round(float64(n)/float64(peak)*100), "", fmt.Sprintf("%d groups", n))
	}
	return l
}
