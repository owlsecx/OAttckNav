<h1 align="center">🦉 OAttckNav</h1>

<p align="center"><b>MITRE ATT&CK Navigator & Coverage</b><br/>
Technique & group search · Navigator layers · Coverage grading · Gap analysis · Merge / diff</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-OCore-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.21%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000" alt="OwlSec Toolkit"/>
  <img src="https://img.shields.io/badge/Version-2.0.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OAttckNav/releases/tag/v2.0.0"><b>⬇️ Download v2.0.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Use only on systems you own or have explicit written permission to test. Unauthorised use is illegal.

## 📌 Overview

OAttckNav puts the MITRE ATT&CK Enterprise dataset (706 techniques, 174 groups) in your terminal. You can look up techniques and threat groups, build official ATT&CK Navigator layers, and grade your detection coverage. It compares your coverage with a specific group's TTPs to show the gaps you need to close.

## ✨ Features

- Technique and threat-group search and lookup across the full Enterprise dataset
- Builds ATT&CK Navigator v4.5 layer JSON from a group, platform, technique-ID list or keyword
- Coverage scoring per tactic with a grade and gap findings
- Coverage vs. threat-group comparison showing the uncovered techniques that group uses
- Layer merge and diff, plus technique prevalence across all groups ("top TTPs")
- ASCII tactic matrix / heatmap and reports in TXT / JSON / Markdown / CSV
- **HTML report** with `--save report.html`
- **Only layers are graded** — other JSON files are refused

## ⚙️ Requirements

- **Linux**
- From source: **Go 1.21+** (standard library only)

## 📥 Install

```bash
git clone https://github.com/owlsecx/OAttckNav.git
cd OAttckNav
go build -o OAttckNav .
./OAttckNav
```

## 🚀 Usage

```bash
OAttckNav                                  # interactive menu
OAttckNav --technique T1059
OAttckNav --group APT29 --layer apt29.json
OAttckNav --coverage my_layer.json --vs APT29
OAttckNav --prevalence
OAttckNav --help
```

## 🗂️ Project layout

Go sources in `package main`: `main`, `ui`, `input`, `config`, `settings`, `dataset`, `layer`, `coverage`, `groups`, `merge`, `matrix`, `reports`, `export`, `format`, `help`, `interactive`, `menu` and `cli`.

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OAttckNav/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
