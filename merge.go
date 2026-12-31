package main

import (
	"fmt"
	"sort"
	"strconv"
)

// ═══════════════════════════════════════════════════════════════
// MERGE / DIFF
// ═══════════════════════════════════════════════════════════════

func mergeLayers(a, b *navLayer) *navLayer {
	out := newLayer("Merged: "+a.Name+" + "+b.Name, "union of two layers")
	for _, t := range a.Techniques {
		out.set(t.TechniqueID, t.Score, t.Color, t.Comment)
	}
	for _, t := range b.Techniques {
		if out.ids()[t.TechniqueID] {
			// keep the higher score
			for i := range out.Techniques {
				if out.Techniques[i].TechniqueID == t.TechniqueID && t.Score > out.Techniques[i].Score {
					out.Techniques[i].Score = t.Score
				}
			}
		} else {
			out.set(t.TechniqueID, t.Score, t.Color, t.Comment)
		}
	}
	return out
}

func diffReport(a, b *navLayer, an, bn string) *Report {
	r := newReport("Layer Diff", an+" ↔ "+bn)
	am, bm := map[string]layerTechnique{}, map[string]layerTechnique{}
	for _, t := range a.Techniques {
		am[t.TechniqueID] = t
	}
	for _, t := range b.Techniques {
		bm[t.TechniqueID] = t
	}
	added, removed, changed := 0, 0, 0
	var rows [][]string
	for id, bt := range bm {
		if at, ok := am[id]; !ok {
			added++
			rows = append(rows, []string{color("ADDED", cGreen), id, techName(id), fmt.Sprintf("score %.0f", bt.Score)})
		} else if at.Score != bt.Score {
			changed++
			rows = append(rows, []string{color("CHANGED", cYellow), id, techName(id), fmt.Sprintf("%.0f → %.0f", at.Score, bt.Score)})
		}
	}
	for id := range am {
		if _, ok := bm[id]; !ok {
			removed++
			rows = append(rows, []string{color("REMOVED", cRed), id, techName(id), ""})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i][1] < rows[j][1] })
	r.AddHL("Added", strconv.Itoa(added))
	r.AddHL("Removed", strconv.Itoa(removed))
	r.Add("Changed", strconv.Itoa(changed))
	if added+removed+changed == 0 {
		r.Add("Result", "layers are identical")
	} else {
		r.exitCode = 1
	}
	r.SetTable([]string{"Change", "Technique", "Name", "Detail"}, rows)
	return r
}

func techName(id string) string {
	if t, ok := lookupTechnique(id); ok {
		return trunc(t.Name, 40)
	}
	return ""
}
