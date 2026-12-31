package main

import (
	"fmt"
	"math"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// MATRIX
// ═══════════════════════════════════════════════════════════════

func matrixReport(l *navLayer, src string) *Report {
	r := newReport("ATT&CK Matrix", src)
	have := map[string]float64{}
	for _, t := range l.Techniques {
		have[t.TechniqueID] = t.Score
		have[baseTechniqueID(t.TechniqueID)] = math.Max(have[baseTechniqueID(t.TechniqueID)], t.Score)
	}
	var b strings.Builder
	for _, tc := range tacticOrder {
		base := []technique{}
		for _, t := range techByTactic[tc] {
			if !t.Sub {
				base = append(base, t)
			}
		}
		covered := 0
		for _, t := range base {
			if _, ok := have[t.ID]; ok {
				covered++
			}
		}
		fmt.Fprintf(&b, "%-22s %s %d/%d\n", tacticTitle(tc), hbar(ratio(covered, len(base)), 24, tacticColor(ratio(covered, len(base))*100)), covered, len(base))
	}
	r.Body = b.String()
	cov := computeCoverage(l)
	r.Grade = coverageGrade(cov.Percent)
	r.AddHL("Overall", fmt.Sprintf("%.1f%% base coverage", cov.Percent))
	r.Note("Each bar is one tactic (column of the ATT&CK matrix); fill = share of its base techniques covered.")
	return r
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
