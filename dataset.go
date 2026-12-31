package main

import (
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// INDEXES
// ═══════════════════════════════════════════════════════════════

var (
	techByID     = map[string]technique{}
	techByTactic = map[string][]technique{}
	groupByID    = map[string]threatGroup{}
	baseTechs    = map[string]bool{}
)

// tacticAlias maps the dataset's non-standard tactic shortnames to the
// official ATT&CK Enterprise ones so coverage and the matrix line up.
var tacticAlias = map[string]string{
	"stealth":            "defense-evasion",
	"defense-impairment": "defense-evasion",
	"privesc":            "privilege-escalation",
	"command-control":    "command-and-control",
	"cred-access":        "credential-access",
}

func normTactic(t string) string {
	if a, ok := tacticAlias[t]; ok {
		return a
	}
	return t
}

func init() {
	for i := range techniques {
		seen := map[string]bool{}
		var norm []string
		for _, tc := range techniques[i].Tactics {
			n := normTactic(tc)
			if !seen[n] {
				seen[n] = true
				norm = append(norm, n)
			}
		}
		techniques[i].Tactics = norm
	}
	for _, t := range techniques {
		techByID[t.ID] = t
		for _, tc := range t.Tactics {
			techByTactic[tc] = append(techByTactic[tc], t)
		}
		if !t.Sub {
			baseTechs[t.ID] = true
		}
	}
	for _, g := range threatGroups {
		groupByID[g.ID] = g
	}
}

var tacticTitles = map[string]string{
	"reconnaissance": "Reconnaissance", "resource-development": "Resource Development", "initial-access": "Initial Access",
	"execution": "Execution", "persistence": "Persistence", "privilege-escalation": "Privilege Escalation",
	"defense-evasion": "Defense Evasion", "credential-access": "Credential Access", "discovery": "Discovery",
	"lateral-movement": "Lateral Movement", "collection": "Collection", "command-and-control": "Command and Control",
	"exfiltration": "Exfiltration", "impact": "Impact",
}

func tacticTitle(s string) string {
	if t, ok := tacticTitles[s]; ok {
		return t
	}
	return s
}

func baseTechniqueID(id string) string {
	if i := strings.Index(id, "."); i >= 0 {
		return id[:i]
	}
	return id
}

func countBaseTechniques() int { return len(baseTechs) }

func lookupTechnique(id string) (technique, bool) {
	t, ok := techByID[strings.ToUpper(strings.TrimSpace(id))]
	return t, ok
}

func lookupGroup(q string) (threatGroup, bool) {
	q = strings.TrimSpace(q)
	if g, ok := groupByID[strings.ToUpper(q)]; ok {
		return g, true
	}
	for _, g := range threatGroups {
		if strings.EqualFold(g.Name, q) {
			return g, true
		}
		for _, a := range g.Aliases {
			if strings.EqualFold(a, q) {
				return g, true
			}
		}
	}
	return threatGroup{}, false
}
