package main

import (
	"fmt"
)

// ═══════════════════════════════════════════════════════════════
// COVERAGE
// ═══════════════════════════════════════════════════════════════

type coverage struct {
	Total, Covered         int
	TotalBase, CoveredBase int
	PerTactic              map[string]int
	TacticTotal            map[string]int
	Percent                float64
}

func computeCoverage(l *navLayer) coverage {
	cov := coverage{PerTactic: map[string]int{}, TacticTotal: map[string]int{}}
	covered := map[string]bool{}
	coveredBase := map[string]bool{}
	for _, t := range l.Techniques {
		if !t.Enabled && t.Score == 0 && t.Color == "" {
			continue
		}
		covered[t.TechniqueID] = true
		coveredBase[baseTechniqueID(t.TechniqueID)] = true
	}
	cov.Total = len(techniques)
	cov.TotalBase = countBaseTechniques()
	cov.Covered = len(covered)
	cov.CoveredBase = len(coveredBase)
	for _, tc := range tacticOrder {
		cov.TacticTotal[tc] = len(techByTactic[tc])
	}
	for id := range covered {
		if t, ok := lookupTechnique(id); ok {
			for _, tc := range t.Tactics {
				cov.PerTactic[tc]++
			}
		}
	}
	if cov.TotalBase > 0 {
		cov.Percent = float64(cov.CoveredBase) / float64(cov.TotalBase) * 100
	}
	return cov
}

func coverageGrade(p float64) string {
	switch {
	case p >= 80:
		return "A+"
	case p >= 65:
		return "A"
	case p >= 50:
		return "B"
	case p >= 35:
		return "C"
	case p >= 20:
		return "D"
	case p >= 5:
		return "E"
	}
	return "F"
}

func coverageReport(l *navLayer, src string) *Report {
	cov := computeCoverage(l)
	r := newReport("ATT&CK Coverage", src)
	r.Grade = coverageGrade(cov.Percent)
	r.AddHL("Coverage", fmt.Sprintf("%.1f%% of base techniques (%d/%d)", cov.Percent, cov.CoveredBase, cov.TotalBase))
	r.Add("With sub-techniques", fmt.Sprintf("%d/%d", cov.Covered, cov.Total))
	r.Add("Layer", l.Name)
	var rows [][]string
	for _, tc := range tacticOrder {
		have, total := cov.PerTactic[tc], cov.TacticTotal[tc]
		pct := 0.0
		if total > 0 {
			pct = float64(have) / float64(total) * 100
		}
		rows = append(rows, []string{tacticTitle(tc), fmt.Sprintf("%d/%d", have, total), hbar(pct/100, 20, tacticColor(pct)) + fmt.Sprintf(" %.0f%%", pct)})
		if pct < 15 {
			r.AddFinding(Finding{ID: "COV-GAP", Severity: SevMedium, Title: fmt.Sprintf("Low coverage of %s (%.0f%%)", tacticTitle(tc), pct),
				Subject: tc, Description: fmt.Sprintf("Only %d of %d techniques in this tactic are covered.", have, total),
				Remediation: "Add detections/mitigations for the highest-prevalence techniques in this tactic."})
		}
	}
	r.SetTable([]string{"Tactic", "Covered", "Coverage"}, rows)
	if len(r.Findings) == 0 {
		r.AddFinding(Finding{Severity: SevInfo, Title: "Every tactic has at least 15% coverage", Subject: l.Name})
	}
	return r
}

func tacticColor(pct float64) string {
	switch {
	case pct >= 50:
		return cGreen
	case pct >= 25:
		return cYellow
	case pct >= 10:
		return cOrange
	}
	return cRed
}
