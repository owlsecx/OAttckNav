package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// REPORTS for single technique / group
// ═══════════════════════════════════════════════════════════════

func techniqueReport(t technique) *Report {
	r := newReport("Technique "+t.ID, t.ID)
	r.AddHL("Name", t.Name)
	var tt []string
	for _, tc := range t.Tactics {
		tt = append(tt, tacticTitle(tc))
	}
	r.Add("Tactics", strings.Join(tt, ", "))
	r.Add("Platforms", strings.Join(t.Platforms, ", "))
	r.Add("Type", map[bool]string{true: "sub-technique", false: "technique"}[t.Sub])
	if t.Sub {
		if p, ok := lookupTechnique(baseTechniqueID(t.ID)); ok {
			r.Add("Parent", p.ID+" "+p.Name)
		}
	}
	// which groups use it
	var groups []string
	for _, g := range threatGroups {
		for _, id := range g.Techs {
			if id == t.ID {
				groups = append(groups, g.Name)
				break
			}
		}
	}
	r.Add("Used by groups", fmt.Sprintf("%d: %s", len(groups), trunc(strings.Join(groups, ", "), 120)))
	r.Body = wrap(t.Desc, 76)
	r.Add("Reference", "https://attack.mitre.org/techniques/"+strings.Replace(t.ID, ".", "/", 1)+"/")
	return r
}

func groupReport(g threatGroup) *Report {
	r := newReport("Group "+g.Name, g.ID)
	r.AddHL("Name", g.Name)
	r.Add("Aliases", strings.Join(g.Aliases, ", "))
	r.Add("Techniques", strconv.Itoa(len(g.Techs)))
	r.Add("Reference", "https://attack.mitre.org/groups/"+g.ID+"/")
	byTactic := map[string][]string{}
	for _, id := range g.Techs {
		if t, ok := lookupTechnique(id); ok {
			for _, tc := range t.Tactics {
				byTactic[tc] = append(byTactic[tc], id+" "+t.Name)
			}
		}
	}
	var rows [][]string
	for _, id := range g.Techs {
		name := id
		var tac string
		if t, ok := lookupTechnique(id); ok {
			name = t.Name
			var tt []string
			for _, tc := range t.Tactics {
				tt = append(tt, tacticTitle(tc))
			}
			tac = strings.Join(tt, ", ")
		}
		if len(rows) < CFG.Rows {
			rows = append(rows, []string{id, trunc(name, 38), trunc(tac, 30)})
		}
	}
	r.SetTable([]string{"Technique", "Name", "Tactics"}, rows)
	return r
}

func wrap(s string, w int) string {
	var b strings.Builder
	line := 0
	for _, word := range strings.Fields(s) {
		if line+len(word)+1 > w {
			b.WriteByte('\n')
			line = 0
		} else if line > 0 {
			b.WriteByte(' ')
			line++
		}
		b.WriteString(word)
		line += len(word)
	}
	return b.String()
}

func saveLayer(l *navLayer, defName string) {
	data, _ := json.MarshalIndent(l, "", "  ")
	if askYN("Save as an ATT&CK Navigator layer (.json)?", true) {
		if p := saveToLocation(data, defName); p != "" {
			hintMsg("Open it at https://mitre-attack.github.io/attack-navigator/ → Open Existing Layer.")
		}
	}
}
