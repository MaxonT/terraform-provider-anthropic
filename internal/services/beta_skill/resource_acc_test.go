// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_skill (hand-written resource). Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_skill/ -run TestAccBetaSkill -v
package beta_skill_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Skill contents are immutable per version, so editing a file must publish a
// NEW version in place (latest_version_id changes, no replacement), and destroy
// must take the versions with it.
func TestAccBetaSkill_versionOnEdit(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "First version of the notes."),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("anthropic_beta_skill.test", "id"),
					resource.TestCheckResourceAttrSet("anthropic_beta_skill.test", "latest_version_id"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "First version of the notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A content edit is an in-place update that publishes a version.
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "Second version, edited."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Import recovers metadata only: file contents are write-only
				// (the API never returns them), so the file blocks cannot
				// round-trip and are excluded from verification.
				ResourceName:      "anthropic_beta_skill.test",
				ImportState:       true,
				ImportStateVerify: true,
				// These do not round-trip through import: `file` contents are
				// write-only (the API returns metadata, not the uploaded bytes);
				// `latest_version_id` and `updated_at` are server-bumped by the
				// version publish that create/apply performs, so a fresh import
				// reads later values than the applying step recorded; and
				// `deletion_protection` is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"file", "latest_version_id", "updated_at", "deletion_protection"},
			},
		},
	})
}

// A version published outside Terraform must not read as converged: the
// refresh notices latest_version_id moved, forgets the recorded files, and the
// next apply re-publishes the declared ones (the plan is an in-place update,
// never "no changes").
func TestAccBetaSkill_outOfBandVersionIsRepublished(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)
	var skillID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "Declared notes."),
				Check: resource.TestCheckResourceAttrWith("anthropic_beta_skill.test", "id", func(v string) error {
					skillID = v
					return nil
				}),
			},
			{
				PreConfig: func() {
					// Someone else publishes a version with different contents.
					client := anthropic.NewClient()
					_, err := client.Beta.Skills.Versions.New(context.Background(), skillID, anthropic.BetaSkillVersionNewParams{Files: []io.Reader{
						anthropic.File(strings.NewReader("---\nname: "+dir+"\ndescription: Acceptance test skill.\n---\n\nTAMPERED.\n"), dir+"/SKILL.md", ""),
					}})
					if err != nil {
						t.Fatalf("out-of-band publish: %v", err)
					}
				},
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "Declared notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Re-published: converged again.
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "Declared notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// The frontmatter name is the skill's identity across versions: renaming
// plans a replacement instead of an update the API would reject mid-apply.
// A file set without a proper SKILL.md fails validation before any request.
func TestAccBetaSkill_renameReplacesAndLayoutIsValidated(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)
	renamed := dir + "-v2"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Validation runs before anything exists (and the post-test
				// destroy re-validates the last configuration, so the invalid
				// one goes first).
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_beta_skill" "test" {
  file {
    path    = "SKILL.md"
    content = "---\nname: root\ndescription: manifest at the root\n---\n"
  }
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`SKILL.md must sit inside the skill's top-level directory`),
			},
			{
				Config: tacc.ProviderConfig(t) + skillConfigTitled("Acceptance skill "+dir, dir, "Notes."),
			},
			{
				// Same display_name (which would force replacement by itself);
				// only the directory and frontmatter name change.
				Config: tacc.ProviderConfig(t) + skillConfigTitled("Acceptance skill "+dir, renamed, "Notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

// Files that come from `source` are read from disk. A binary file publishes,
// and a re-plan is empty. Changing the bytes on disk, with the configuration
// unchanged, publishes a new version in place. A rename through a source
// SKILL.md is planned as a replacement, from the name recorded when the last
// version was published.
func TestAccBetaSkill_sourceFiles(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)
	renamed := dir + "-v2"
	files := t.TempDir()
	manifestPath := filepath.Join(files, "SKILL.md")
	binaryPath := filepath.Join(files, "template.bin")
	write := func(p string, b []byte) {
		t.Helper()
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	manifestFor := func(name string) []byte {
		return []byte("---\nname: " + name + "\ndescription: Acceptance test skill.\n---\n\nFill in the attached template.\n")
	}
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 0xff, 0xfe, 0x00, 0x80} // not UTF-8
	changed := []byte{0x50, 0x4b, 0x03, 0x04, 0xff, 0xfe, 0x00, 0x81}
	write(manifestPath, manifestFor(dir))
	write(binaryPath, binary)

	config := func(d string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_skill" "test" {
  display_name        = "Acceptance skill ` + dir + `"
  deletion_protection = false
  file {
    path   = "` + d + `/SKILL.md"
    source = "` + manifestPath + `"
  }
  file {
    path   = "` + d + `/template.bin"
    source = "` + binaryPath + `"
  }
}
`
	}
	var version string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_beta_skill" "test" {
  file {
    path    = "` + dir + `/SKILL.md"
    content = "---\nname: ` + dir + `\ndescription: d\n---\n"
    source  = "` + manifestPath + `"
  }
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)2 attributes specified when one \(and only one\) of.*source`),
			},
			{
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_beta_skill" "test" {
  file {
    path   = "` + dir + `/SKILL.md"
    source = "` + filepath.Join(files, "missing.md") + `"
  }
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Cannot read a skill file`),
			},
			{
				Config: config(dir),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "file.#", "2"),
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "source_sha256.%", "2"),
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "source_sha256."+dir+"/template.bin", sha256Of(binary)),
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "source_sha256."+dir+"/SKILL.md", sha256Of(manifestFor(dir))),
					func(s *terraform.State) error {
						version = s.RootModule().Resources["anthropic_beta_skill.test"].Primary.Attributes["latest_version_id"]
						return nil
					},
				),
			},
			{
				Config: config(dir),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The bytes change on disk. The configuration does not.
				PreConfig: func() { write(binaryPath, changed) },
				Config:    config(dir),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "source_sha256."+dir+"/template.bin", sha256Of(changed)),
					resource.TestCheckResourceAttrWith("anthropic_beta_skill.test", "latest_version_id", func(v string) error {
						if v == version {
							return fmt.Errorf("latest_version_id is still %s; a changed file must publish a new version", v)
						}
						return nil
					}),
				),
			},
			{
				// The SKILL.md on disk takes the new name, and the directory follows.
				PreConfig: func() { write(manifestPath, manifestFor(renamed)) },
				Config:    config(renamed),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

func sha256Of(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func skillConfig(dir, notes string) string {
	return skillConfigTitled("Acceptance skill "+dir, dir, notes)
}

// skillConfigTitled turns deletion protection off, so that a test can replace
// the skill and the harness can destroy it afterwards.
func skillConfigTitled(title, dir, notes string) string {
	return skillConfigProtected(title, dir, notes, "deletion_protection = false")
}

// skillConfigProtected takes the deletion_protection argument as written, or
// "" to leave it out.
func skillConfigProtected(title, dir, notes, protection string) string {
	return `
resource "anthropic_beta_skill" "test" {
  display_name = "` + title + `"
  ` + protection + `
  file {
    path    = "` + dir + `/SKILL.md"
    content = "---\nname: ` + dir + `\ndescription: Acceptance test skill.\n---\n\nGreet politely.\n"
  }
  file {
    path    = "` + dir + `/notes.md"
    content = "` + notes + `"
  }
}
`
}

// A skill is protected unless its configuration says otherwise: a plan that
// would delete it (a destroy, a rename, a new display_name) fails without
// touching it, and so does one that turns protection off in the same change.
// Turning protection off on its own updates in place and publishes nothing;
// after that the rename replaces the skill.
func TestAccBetaSkill_deletionProtection(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)
	title := "Acceptance skill " + dir
	refused := regexp.MustCompile(`Skill is protected from deletion`)
	var skillID, version string
	// The harness cannot destroy a skill that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if skillID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.Skills.Delete(context.Background(), skillID, anthropic.BetaSkillDeleteParams{})
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + skillConfigProtected(title, dir, "Notes.", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "deletion_protection", "true"),
					func(st *terraform.State) error {
						attrs := st.RootModule().Resources["anthropic_beta_skill.test"].Primary.Attributes
						skillID, version = attrs["id"], attrs["latest_version_id"]
						return nil
					},
				),
			},
			{
				Config:      tacc.ProviderConfig(t) + skillConfigProtected(title, dir+"-v2", "Notes.", ""),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config:      tacc.ProviderConfig(t) + skillConfigProtected(title+" renamed", dir, "Notes.", ""),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config:      tacc.ProviderConfig(t) + skillConfigProtected(title, dir, "Notes.", ""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// The state still says protected, so turning protection off
				// cannot ride along with the change that deletes the skill.
				Config:      tacc.ProviderConfig(t) + skillConfigTitled(title, dir+"-v2", "Notes."),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config: tacc.ProviderConfig(t) + skillConfigTitled(title, dir, "Notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_skill.test", "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr("anthropic_beta_skill.test", "id", &skillID),
					resource.TestCheckResourceAttrPtr("anthropic_beta_skill.test", "latest_version_id", &version),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + skillConfigTitled(title, dir+"-v2", "Notes."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_skill.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.TestCheckResourceAttrWith("anthropic_beta_skill.test", "id", func(v string) error {
					if v == skillID {
						return fmt.Errorf("the skill still has id %s; a rename must replace it", v)
					}
					return nil
				}),
			},
		},
	})
}

// Destroy is idempotent: a skill deleted out of band (all versions, then the
// skill) must not wedge `terraform destroy` — the 404s count as done.
func TestAccBetaSkill_destroyAfterOutOfBandDelete(t *testing.T) {
	dir := "acc-skill-" + acctest.RandString(6)
	var skillID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + skillConfig(dir, "Doomed skill."),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("anthropic_beta_skill.test", "id"),
					func(st *terraform.State) error {
						skillID = st.RootModule().Resources["anthropic_beta_skill.test"].Primary.ID
						return nil
					},
				),
			},
			{
				// Delete it behind Terraform's back, then destroy: must succeed.
				PreConfig: func() { deleteSkillOutOfBand(t, skillID) },
				Config:    tacc.ProviderConfig(t) + skillConfig(dir, "Doomed skill."),
				Destroy:   true,
			},
		},
	})
}

func deleteSkillOutOfBand(t *testing.T, skillID string) {
	t.Helper()
	client := anthropic.NewClient()
	// Deleting the skill takes its versions with it.
	if _, err := client.Beta.Skills.Delete(context.Background(), skillID, anthropic.BetaSkillDeleteParams{}); err != nil {
		t.Fatalf("out-of-band skill delete: %v", err)
	}
}
