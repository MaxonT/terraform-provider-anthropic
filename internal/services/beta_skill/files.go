// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Hand-written helpers for the skill's file set: the layout rules the API
// enforces on every upload, the bytes each file uploads, and the frontmatter
// `name` that identifies a skill across its versions.
package beta_skill

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"

	yaml "go.yaml.in/yaml/v3"
)

// skillMD locates the manifest among the declared paths and applies the
// upload's layout rules (mirroring the API's, so a bad layout fails at plan
// time rather than midway through an apply): every path relative (no leading
// "/"), unique, and under one top-level directory, whose SKILL.md — spelled in
// capitals, directly inside that directory — is the manifest. Files named
// skill.md deeper down are ordinary content. It returns the directory.
func skillMD(paths []string) (dir string, err error) {
	var manifests, deeper []string
	seen := make(map[string]bool, len(paths))
	for _, p := range paths {
		if seen[p] {
			return "", fmt.Errorf("two files have the path %q; every file in the set needs its own path", p)
		}
		seen[p] = true
		if err := validPath(p); err != nil {
			return "", err
		}
		if strings.HasPrefix(p, "/") {
			return "", fmt.Errorf("file paths are relative to the skill directory and must not start with \"/\": %q", p)
		}
		segments := strings.Split(p, "/")
		if !strings.EqualFold(segments[len(segments)-1], "skill.md") {
			continue
		}
		switch len(segments) {
		case 1:
			return "", fmt.Errorf("SKILL.md must sit inside the skill's top-level directory (\"<directory>/SKILL.md\"), not at %q", p)
		case 2:
			manifests = append(manifests, p)
		default:
			deeper = append(deeper, p)
		}
	}
	switch {
	case len(manifests) == 0 && len(deeper) > 0:
		return "", fmt.Errorf("SKILL.md must sit directly inside the top-level directory, not deeper: %q", deeper[0])
	case len(manifests) == 0:
		return "", fmt.Errorf("the file set must contain a SKILL.md (as \"<directory>/SKILL.md\")")
	case len(manifests) > 1:
		return "", fmt.Errorf("the file set must contain exactly one top-level SKILL.md; found %d: %s", len(manifests), strings.Join(manifests, ", "))
	}
	segments := strings.Split(manifests[0], "/")
	if segments[1] != "SKILL.md" {
		return "", fmt.Errorf("the manifest must be spelled SKILL.md (capitals); got %q", manifests[0])
	}
	dir = segments[0]
	for _, p := range paths {
		if !strings.HasPrefix(p, dir+"/") {
			return "", fmt.Errorf("every file must live under the skill's top-level directory %q; %q does not", dir+"/", p)
		}
	}
	return dir, nil
}

// validPath rejects the characters that would break the upload: the path is
// the part's filename in the multipart request, whose header a line break or
// NUL would end early (quotes and backslashes are escaped there).
func validPath(p string) error {
	if strings.ContainsAny(p, "\r\n\x00") {
		return fmt.Errorf("file paths may not contain line breaks or NUL characters: %q", p)
	}
	return nil
}

// fileReader supplies a file's content the way fileBytes does.
type fileReader func(BetaSkillFileModel) (content []byte, known bool, err error)

// fileBytes is a file's content: the text of `content`, or the bytes of the
// file on disk that `source` names. known is false while the value is not known
// yet; err means the source file cannot be read.
func fileBytes(f BetaSkillFileModel) (content []byte, known bool, err error) {
	if !f.Source.IsNull() {
		if f.Source.IsUnknown() {
			return nil, false, nil
		}
		b, err := os.ReadFile(f.Source.ValueString())
		if err != nil {
			return nil, true, fmt.Errorf("cannot read the source of file %q: %w", f.Path.ValueString(), err)
		}
		return b, true, nil
	}
	if f.Content.IsUnknown() {
		return nil, false, nil
	}
	return []byte(f.Content.ValueString()), true, nil
}

// sha256Hex is the SHA-256 of b as lowercase hex, the form filesha256() gives.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// sourceHashes reads every file whose content comes from `source` and returns
// the SHA-256 of each, keyed by the file's path. known is false while a path
// or a source is not known yet.
func sourceHashes(files []BetaSkillFileModel) (hashes map[string]string, known bool, err error) {
	hashes = map[string]string{}
	for _, f := range files {
		if f.Source.IsNull() {
			continue
		}
		if f.Path.IsUnknown() || f.Source.IsUnknown() {
			return nil, false, nil
		}
		b, _, err := fileBytes(f)
		if err != nil {
			return nil, true, err
		}
		hashes[f.Path.ValueString()] = sha256Hex(b)
	}
	return hashes, true, nil
}

// hashesValue is the source_sha256 value that records hashes: null when no
// file comes from `source`, so a skill without such files never shows the
// attribute changing.
func hashesValue(ctx context.Context, hashes map[string]string) customfield.Map[types.String] {
	if len(hashes) == 0 {
		return customfield.NullMap[types.String](ctx)
	}
	elems := make(map[string]types.String, len(hashes))
	for p, h := range hashes {
		elems[p] = types.StringValue(h)
	}
	return customfield.NewMapMust(ctx, elems)
}

// maxFrontmatter is the largest frontmatter the API accepts.
const maxFrontmatter = 256_000

// frontmatter returns the YAML between SKILL.md's fences, found the way the
// API finds it: leading blank lines (ASCII white space only) are skipped, the
// opening line is "---", and the frontmatter ends at the first "\n---\n" (else
// "\n---\r\n") after it. Everything else — a byte-order mark or an exotic
// blank first, an opening line that is not exactly the fence, a closing fence
// followed by spaces or standing at the very end of the file, an oversized
// block — is not frontmatter here.
func frontmatter(skillMD string) (string, bool) {
	start := 0
	for start < len(skillMD) {
		end := strings.IndexByte(skillMD[start:], '\n')
		line := skillMD[start:]
		if end >= 0 {
			line = skillMD[start : start+end]
		}
		// Only ASCII blanks make a line skippable; a line of anything else
		// (NEL, NBSP, an ideographic space) is not clearly blank to every
		// reader, so the file then has no frontmatter here.
		if strings.Trim(line, " \t\r\v\f") != "" {
			break
		}
		if end < 0 {
			start = len(skillMD)
			break
		}
		start += end + 1
	}
	doc := skillMD[start:]
	if !strings.HasPrefix(doc, "---\n") && !strings.HasPrefix(doc, "---\r\n") {
		return "", false
	}
	end := strings.Index(doc[3:], "\n---\n")
	if end < 0 {
		end = strings.Index(doc[3:], "\n---\r\n")
	}
	// end indexes doc[3:], so the fence starts at end+3 of doc and the YAML
	// is doc[4:end+3]; adjacent fences leave it empty, which the API rejects.
	if end < 0 || end+3 <= 4 || end+3 > maxFrontmatter {
		return "", false
	}
	return doc[4 : end+3], true
}

// frontmatterName extracts the `name:` scalar from SKILL.md's YAML
// frontmatter — from which the API derives the identity a skill keeps across
// its versions. It reports false when there is no frontmatter or no name, or
// when the name cannot be read with certainty: not a plain or quoted string on
// the key's own line (block and flow scalars, anchors, tags, typed values), a
// mapping key that is not a plain string, a tab on that line or a comment
// after the value or a NEL/LS/PS anywhere (all read differently by YAML 1.1
// and 1.2 parsers), or YAML that does not parse. Callers then leave the
// judgement to the API. A wrong "true" here would plan a destructive
// replacement, so every doubtful form is a "false".
func frontmatterName(skillMD string) (name string, ok bool) {
	text, found := frontmatter(skillMD)
	if !found {
		return "", false
	}
	// NEL, LS and PS are line breaks to a YAML 1.1 parser and ordinary
	// characters to a YAML 1.2 one: a manifest containing any has no single
	// reading. CRLF and lone CR become "\n", as the API reads them.
	if strings.ContainsAny(text, "\u0085\u2028\u2029") {
		return "", false
	}
	if strings.IndexByte(text, '\r') >= 0 {
		text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	}
	defer func() {
		if recover() != nil {
			name, ok = "", false
		}
	}()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil || doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return "", false
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode || root.Anchor != "" || root.Tag != "!!map" {
		return "", false
	}
	var key, value *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		// A key that is not a plain string — an alias, a merge ("<<"), a
		// collection — can stand for or bring in another `name`.
		if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" {
			return "", false
		}
		if k.Value == "name" {
			if key != nil {
				return "", false
			}
			key, value = k, root.Content[i+1]
		}
	}
	if key == nil || value.Kind != yaml.ScalarNode || value.Tag != "!!str" ||
		key.Anchor != "" || value.Anchor != "" || value.Line != key.Line ||
		key.LineComment != "" || value.LineComment != "" {
		return "", false
	}
	switch value.Style {
	case 0, yaml.DoubleQuotedStyle, yaml.SingleQuotedStyle:
	default:
		return "", false
	}
	if line := strings.Split(text, "\n")[key.Line-1]; strings.ContainsRune(line, '\t') {
		return "", false
	}
	return value.Value, value.Value != ""
}

// skillSlug matches a name that is already in the API's canonical form
// (lower-case letters and digits in hyphen-separated runs). The API compares
// names after normalizing them to this form, so only names already in it can
// be compared here without reproducing the normalization.
var skillSlug = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
