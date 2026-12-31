package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// LAYER CONSTRUCTION
// ═══════════════════════════════════════════════════════════════

func newLayer(name, desc string) *navLayer {
	return &navLayer{Name: name, Description: desc, Domain: CFG.Domain,
		Versions: layerVersions{Attack: "15", Navigator: "4.9.5", Layer: "4.5"},
		Gradient: layerGradient{Colors: []string{"#ffffff", "#ffa366", "#ff0000"}, MinValue: 0, MaxValue: 100}}
}

func (l *navLayer) set(id string, score float64, color, comment string) {
	id = strings.ToUpper(id)
	for i := range l.Techniques {
		if l.Techniques[i].TechniqueID == id {
			l.Techniques[i].Score = score
			if color != "" {
				l.Techniques[i].Color = color
			}
			if comment != "" {
				l.Techniques[i].Comment = comment
			}
			return
		}
	}
	l.Techniques = append(l.Techniques, layerTechnique{TechniqueID: id, Score: score, Color: color, Comment: comment, Enabled: true})
}

func (l *navLayer) ids() map[string]bool {
	m := map[string]bool{}
	for _, t := range l.Techniques {
		m[t.TechniqueID] = true
	}
	return m
}

func layerFromGroup(g threatGroup) *navLayer {
	l := newLayer("TTPs: "+g.Name, fmt.Sprintf("%s (%s) techniques, from OAttckNav", g.Name, g.ID))
	for _, id := range g.Techs {
		cmt := ""
		if t, ok := lookupTechnique(id); ok {
			cmt = t.Name
		}
		l.set(id, 100, "", cmt)
	}
	return l
}

func layerFromPlatform(platform string) *navLayer {
	l := newLayer("Platform: "+platform, platform+" techniques")
	for _, t := range techniques {
		for _, p := range t.Platforms {
			if strings.EqualFold(p, platform) {
				l.set(t.ID, 50, "", t.Name)
			}
		}
	}
	l.Filters = &layerFilters{Platforms: []string{platform}}
	return l
}

func layerFromIDs(ids []string, name string) (*navLayer, []string) {
	l := newLayer(name, "techniques from a list")
	var unknown []string
	for _, id := range ids {
		id = strings.ToUpper(strings.TrimSpace(id))
		if id == "" {
			continue
		}
		if t, ok := lookupTechnique(id); ok {
			l.set(id, 100, "", t.Name)
		} else {
			unknown = append(unknown, id)
		}
	}
	return l, unknown
}

func layerFromSearch(q string) *navLayer {
	l := newLayer("Search: "+q, "techniques matching "+q)
	for _, t := range searchTechniques(q) {
		l.set(t.ID, 100, "", t.Name)
	}
	return l
}

func searchTechniques(q string) []technique {
	q = strings.ToLower(q)
	var out []technique
	for _, t := range techniques {
		if strings.Contains(strings.ToLower(t.ID+" "+t.Name+" "+t.Desc), q) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func searchGroups(q string) []threatGroup {
	q = strings.ToLower(q)
	var out []threatGroup
	for _, g := range threatGroups {
		hay := strings.ToLower(g.ID + " " + g.Name + " " + strings.Join(g.Aliases, " "))
		if strings.Contains(hay, q) {
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func loadLayer(path string) (*navLayer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l navLayer
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("not a valid Navigator layer JSON: %v", err)
	}
	// any JSON object can be read as an empty layer; a layer has a list of techniques
	var has struct {
		Techniques *json.RawMessage `json:"techniques"`
	}
	if json.Unmarshal(data, &has) != nil || has.Techniques == nil {
		return nil, errors.New("not a Navigator layer: there is no list of techniques in it")
	}
	return &l, nil
}
