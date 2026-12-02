// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import "testing"

func TestSkillMDLayoutRules(t *testing.T) {
	dir, err := skillMD([]string{"notes/SKILL.md", "notes/refs/a.md"})
	if err != nil || dir != "notes" {
		t.Fatalf("valid layout: dir=%q err=%v", dir, err)
	}
	// Quotes, backslashes and tabs are unusual but harmless: the upload escapes
	// or carries them as they are.
	if _, err = skillMD([]string{"notes/SKILL.md", "notes/say \"hi\".md", "notes/a\\b.md", "notes/tab\there.md"}); err != nil {
		t.Fatalf("quoted, backslashed and tabbed paths: %v", err)
	}
	// Files named skill.md below the top level are content, not manifests.
	dir, err = skillMD([]string{"notes/SKILL.md", "notes/examples/skill.md", "notes/templates/SKILL.md"})
	if err != nil || dir != "notes" {
		t.Fatalf("nested skill.md content: dir=%q err=%v", dir, err)
	}
	for name, paths := range map[string][]string{
		"missing":        {"notes/a.md"},
		"two manifests":  {"a/SKILL.md", "b/SKILL.md"},
		"only nested":    {"a/b/SKILL.md", "a/c.md"},
		"at root":        {"SKILL.md"},
		"too deep":       {"a/b/SKILL.md"},
		"wrong casing":   {"a/skill.md"},
		"outside dir":    {"a/SKILL.md", "b/other.md"},
		"leading slash":  {"/a/SKILL.md"},
		"duplicate path": {"a/SKILL.md", "a/b.md", "a/b.md"},
		"line break":     {"a/SKILL.md", "a/b\r\nContent-Type: text/x.md"},
		"bare newline":   {"a/SKILL.md", "a/b\n.md"},
		"nul":            {"a/SKILL.md", "a/b\x00.md"},
	} {
		if _, err := skillMD(paths); err == nil {
			t.Errorf("%s: expected an error for %v", name, paths)
		}
	}
}

// The fences are found the way the API finds them; a manifest the API would
// reject as having no frontmatter must read as having none here too.
func TestFrontmatterFences(t *testing.T) {
	cases := map[string]struct {
		md   string
		yaml string
		ok   bool
	}{
		"plain":               {"---\nname: a\n---\nbody", "name: a", true},
		"crlf fences":         {"---\r\nname: a\r\n---\r\nbody", "\nname: a\r", true},
		"cr opener":           {"---\rname: a\n---\nbody", "", false},
		"leading blank lines": {"\n \t\n---\nname: a\n---\n", "name: a", true},
		"leading nbsp line":   {"\u00a0\n---\nname: a\n---\n", "", false},
		"leading nel line":    {"\u0085\n---\nname: a\n---\n", "", false},
		"body rule later":     {"---\nname: a\n---\nbody\n---\nmore", "name: a", true},
		"empty body":          {"---\nname: a\n---\n", "name: a", true},
		"bom":                 {"\uFEFF---\nname: a\n---\n", "", false},
		"no final newline":    {"---\nname: a\n---", "", false},
		"trailing spaces":     {"---\nname: a\n---  \nbody", "", false},
		"four dashes":         {"----\nname: a\n---\n", "", false},
		"cr only":             {"---\rname: a\r---\r", "", false},
		"unterminated":        {"---\nname: a\nbody", "", false},
		"not first":           {"intro\n---\nname: a\n---\n", "", false},
		"adjacent fences":     {"---\n---\nbody", "", false},
	}
	for label, c := range cases {
		got, ok := frontmatter(c.md)
		if ok != c.ok || got != c.yaml {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", label, got, ok, c.yaml, c.ok)
		}
	}
}

func TestFrontmatterName(t *testing.T) {
	cases := map[string]struct {
		md   string
		name string
		ok   bool
	}{
		"plain":               {"---\nname: pdf-tools\ndescription: x\n---\nbody", "pdf-tools", true},
		"quoted":              {"---\ndescription: x\nname: \"pdf tools\"\n---\n", "pdf tools", true},
		"single quoted":       {"---\nname: 'pdf'\n---\n", "pdf", true},
		"quoted key":          {"---\n\"name\": pdf\n---\n", "pdf", true},
		"crlf":                {"---\r\nname: pdf\r\ndescription: x\r\n---\r\nbody", "pdf", true},
		"cr inside":           {"---\nname: pdf\rdescription: x\n---\n", "pdf", true},
		"escapes":             {"---\nname: \"a \\\"b\\\" \\u0063\"\n---\n", `a "b" c`, true},
		"doubled quote":       {"---\nname: 'it''s'\n---\n", "it's", true},
		"hash inside plain":   {"---\nname: c#-tools\n---\n", "c#-tools", true},
		"hash inside quotes":  {"---\nname: \"a # b\"\n---\n", "a # b", true},
		"digit-led text":      {"---\nname: 3d-printing\n---\n", "3d-printing", true},
		"dash word":           {"---\nname: -tools\n---\n", "-tools", true},
		"folded continuation": {"---\nname: pdf\n  tools\ndescription: x\n---\n", "pdf tools", true},
		// NEL, LS and PS are line breaks to YAML 1.1 only: no single reading.
		"nel on name line": {"---\nname: pdf\u0085description: x\n---\n", "", false},
		"ls elsewhere":     {"---\na: 1\u2028b: 2\nname: pdf\n---\n", "", false},
		"ps in value":      {"---\nname: pdf\ndescription: \"x\u2029y\"\n---\n", "", false},

		// A comment after the value: the API can keep it as part of the name.
		"comment":          {"---\nname: pdf # the name\n---\n", "", false},
		"quoted + comment": {"---\nname: \"pdf-tools\" # primary\n---\n", "", false},
		// A tab on the line: YAML 1.1 parsers reject it, 1.2 parsers skip it.
		"tab comment":      {"---\nname: pdf\t# the name\n---\n", "", false},
		"tab before colon": {"---\nname\t: pdf\n---\n", "", false},
		"tab after colon":  {"---\nname:\tpdf\n---\n", "", false},
		"trailing tab":     {"---\nname: pdf\t\n---\n", "", false},
		"tab elsewhere":    {"---\nname: pdf\ndescription: \"a\tb\"\n---\n", "pdf", true},
		// Not a plain reading of a one-line string.
		"trailing garbage":   {"---\nname: \"pdf\" tools\n---\n", "", false},
		"unclosed quote":     {"---\nname: \"pdf\n---\n", "", false},
		"flow mapping":       {"---\nname: {a: b}\n---\n", "", false},
		"flow sequence":      {"---\nname: [a, b]\n---\n", "", false},
		"tag":                {"---\nname: !!str pdf\n---\n", "", false},
		"custom tag":         {"---\nname: !x pdf\n---\n", "", false},
		"anchor":             {"---\nname: &a pdf\n---\n", "", false},
		"alias":              {"---\nbase: &a pdf\nname: *a\n---\n", "", false},
		"alias key":          {"---\nx: &a name\n*a : other\nname: pdf\n---\n", "", false},
		"merge key":          {"---\nbase: &b {name: other}\n<<: *b\nname: pdf\n---\n", "", false},
		"complex key":        {"---\n? [a]\n: b\nname: pdf\n---\n", "", false},
		"block scalar":       {"---\nname: >\n  folded\n---\n", "", false},
		"literal scalar":     {"---\nname: |\n  lit\n---\n", "", false},
		"value on next line": {"---\nname:\n  pdf\n---\n", "", false},
		"empty value":        {"---\nname:\n---\n", "", false},
		"empty string":       {"---\nname: \"\"\n---\n", "", false},
		"mapping in value":   {"---\nname: pdf: tools\n---\n", "", false},
		"trailing colon":     {"---\nname: pdf:\n---\n", "", false},
		"sequence entry":     {"---\nname: - pdf\n---\n", "", false},
		"typed int":          {"---\nname: 12\n---\n", "", false},
		"typed octal":        {"---\nname: 010\n---\n", "", false},
		"typed underscored":  {"---\nname: 1_0\n---\n", "", false},
		"typed hex":          {"---\nname: 0x1f\n---\n", "", false},
		"typed float":        {"---\nname: -.5\n---\n", "", false},
		"typed infinity":     {"---\nname: .inf\n---\n", "", false},
		"typed date":         {"---\nname: 2026-01-02\n---\n", "", false},
		"typed null":         {"---\nname: ~\n---\n", "", false},
		"typed null word":    {"---\nname: null\n---\n", "", false},
		"typed bool":         {"---\nname: true\n---\n", "", false},
		"duplicate key":      {"---\nname: a\nname: b\n---\n", "", false},
		"missing name":       {"---\ndescription: x\n---\n", "", false},
		"capitalised key":    {"---\nName: pdf\n---\n", "", false},
		"nested key only":    {"---\nmetadata:\n  name: inner\n---\n", "", false},
		"not a mapping":      {"---\n- name: pdf\n---\n", "", false},
		"yaml error later":   {"---\nname: pdf\ndescription: a: b: c\n---\n", "", false},
		// A `name:` at the margin inside another key's quoted value or flow
		// collection is not a key.
		"inside quoted value": {"---\ndescription: \"Converts files.\nname: of the output\nformat.\"\n---\n", "", false},
		"inside flow seq":     {"---\nallowed-tools: [Read,\nname: b]\n---\n", "", false},
		"beside quoted value": {"---\n\"name\": real\ndescription: \"x\nname: fake\ny\"\n---\n", "real", true},
		// Fences the API does not accept (see TestFrontmatterFences).
		"bom":              {"\uFEFF---\nname: pdf\n---\n", "", false},
		"no frontmatter":   {"# Just markdown\nname: nope\n", "", false},
		"unterminated":     {"---\nname: pdf\nbody without end", "", false},
		"cr only":          {"---\rname: pdf\rdescription: x\r---\r", "", false},
		"no final newline": {"---\nname: pdf\n---", "", false},
	}
	for label, c := range cases {
		got, ok := frontmatterName(c.md)
		if ok != c.ok || got != c.name {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", label, got, ok, c.name, c.ok)
		}
	}
}

func TestSkillSlug(t *testing.T) {
	for _, s := range []string{"pdf", "pdf-tools", "3d-printing", "a1-b2-c3", "x"} {
		if !skillSlug.MatchString(s) {
			t.Errorf("%q should be canonical", s)
		}
	}
	for _, s := range []string{"", "PDF", "pdf_tools", "pdf tools", "-pdf", "pdf-", "pdf--tools", "pdf.tools", "pdf/tools", "názov"} {
		if skillSlug.MatchString(s) {
			t.Errorf("%q should not be canonical", s)
		}
	}
}
