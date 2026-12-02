// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for anthropic_beta_tunnel_certificate and its two data
// sources. Run with
//
//	TF_ACC=1 TF_ACC_TUNNELS=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<federation-profile> go test ./internal/services/beta_tunnel_certificate/ -run TestAccTunnelCertificate -v
//
// The profile's federation rule needs the scope `workspace:manage_tunnels` or
// `org:admin`, and the organization must have tunnels enabled.
//
// Destroy archives the tunnel and its certificates, which is permanent. An
// organization can hold 10 tunnels that are not archived, and the test needs
// room for one.
package beta_tunnel_certificate_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	tunnelAddr      = "anthropic_beta_tunnel.test"
	certificateAddr = "anthropic_beta_tunnel_certificate.test"
)

// A certificate is registered on a tunnel, reads back without drift and is found
// by both data sources. The API has no update, so another PEM replaces it and
// archives the old one, in either order. No read returns the PEM, so the import
// (by <tunnel_id>/<certificate_id>) is compared without it, and the first apply
// after an import records the PEM and keeps the certificate. Removing the
// resource archives the last certificate and leaves the tunnel alone.
func TestAccTunnelCertificate_lifecycle(t *testing.T) {
	name := "tf-acc-tcrt-" + acctest.RandString(8)
	first, second, third := newCA(t), newCA(t), newCA(t)
	const createFirst = "lifecycle { create_before_destroy = true }"
	var thirdImportID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.TunnelPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(first, "") + certificatesListed(certificateAddr),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(certificateAddr, "id", regexp.MustCompile(`^tcrt_`)),
					resource.TestCheckResourceAttrPair(certificateAddr, "tunnel_id", tunnelAddr, "id"),
					resource.TestCheckResourceAttr(certificateAddr, "ca_certificate_pem", first.pem),
					resource.TestCheckResourceAttr(certificateAddr, "fingerprint", first.fingerprint),
					resource.TestCheckResourceAttrSet(certificateAddr, "expires_at"),
					resource.TestCheckNoResourceAttr(certificateAddr, "archived_at"),
					resource.TestCheckResourceAttr("data.anthropic_beta_tunnel_certificate.by_id", "fingerprint", first.fingerprint),
					resource.TestCheckOutput("active", fingerprints(first)),
					resource.TestCheckOutput("archived", ""),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(first, "") + certificatesListed(certificateAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(second, "") + certificatesListed(certificateAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(certificateAddr, plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction(tunnelAddr, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(certificateAddr, "fingerprint", second.fingerprint),
					resource.TestCheckOutput("active", fingerprints(second)),
					resource.TestCheckOutput("archived", fingerprints(first)),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(third, createFirst) + certificatesListed(certificateAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(certificateAddr, plancheck.ResourceActionCreateBeforeDestroy),
					},
				},
				// Terraform reads the lists after the create and before the archive,
				// when the tunnel holds both certificates, so the next plan changes
				// the outputs.
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(certificateAddr, "fingerprint", third.fingerprint),
					resource.TestCheckOutput("active", fingerprints(second, third)),
					resource.TestCheckOutput("archived", fingerprints(first)),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(third, createFirst) + certificatesListed(certificateAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(certificateAddr, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckOutput("active", fingerprints(third)),
					resource.TestCheckOutput("archived", fingerprints(first, second)),
					func(s *terraform.State) (err error) {
						thirdImportID, err = certificateImportID(s)
						return err
					},
				),
			},
			{
				// Without the outputs: the import starts from an empty state, where
				// the tunnel they read from is not known yet.
				Config:                  tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(third, createFirst),
				ResourceName:            certificateAddr,
				ImportState:             true,
				ImportStateIdFunc:       certificateImportID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ca_certificate_pem"},
			},
			{
				// Terraform forgets the certificate and the tunnel keeps it, so that
				// the next step can import it into this state.
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + `
removed {
  from = anthropic_beta_tunnel_certificate.test
  lifecycle {
    destroy = false
  }
}
`,
			},
			{
				Config:             tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(third, createFirst),
				ResourceName:       certificateAddr,
				ImportState:        true,
				ImportStateIdFunc:  func(*terraform.State) (string, error) { return thirdImportID, nil },
				ImportStatePersist: true,
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificateConfig(third, createFirst) + certificatesListed(certificateAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(certificateAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(certificateAddr, "ca_certificate_pem", third.pem),
					resource.TestCheckOutput("active", fingerprints(third)),
					resource.TestCheckOutput("archived", fingerprints(first, second)),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(certificateAddr, plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction(tunnelAddr, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// A step of its own, or the lists would be read before the archive.
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + certificatesListed(tunnelAddr),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckOutput("active", ""),
					resource.TestCheckOutput("archived", fingerprints(first, second, third)),
				),
			},
		},
	})
}

// certificateImportID is the certificate's documented import id,
// <tunnel_id>/<certificate_id>.
func certificateImportID(s *terraform.State) (string, error) {
	attributes := s.RootModule().Resources[certificateAddr].Primary.Attributes
	return attributes["tunnel_id"] + "/" + attributes["id"], nil
}

type ca struct {
	pem string
	// fingerprint is what the API reports: the SHA-256 of the DER, in lower-case hex.
	fingerprint string
}

// newCA makes a self-signed CA certificate and throws its key away: the API
// takes only the certificate, and nothing here serves traffic.
func newCA(t *testing.T) ca {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "tf-acc tunnel CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(der)
	return ca{
		pem:         string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		fingerprint: hex.EncodeToString(sum[:]),
	}
}

// fingerprints is how the outputs of certificatesListed write these certificates.
func fingerprints(cas ...ca) string {
	all := make([]string, len(cas))
	for i, c := range cas {
		all[i] = c.fingerprint
	}
	sort.Strings(all)
	return strings.Join(all, ",")
}

// tunnelConfig turns deletion protection off, so that the harness can destroy
// the tunnel afterwards.
func tunnelConfig(name string) string {
	return `
resource "anthropic_beta_tunnel" "test" {
  display_name        = "` + name + `"
  deletion_protection = false
}
`
}

func certificateConfig(c ca, lifecycle string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_tunnel_certificate" "test" {
  tunnel_id          = anthropic_beta_tunnel.test.id
  ca_certificate_pem = %q
  %s
}

data "anthropic_beta_tunnel_certificate" "by_id" {
  tunnel_id      = anthropic_beta_tunnel.test.id
  certificate_id = anthropic_beta_tunnel_certificate.test.id
}
`, c.pem, lifecycle)
}

// certificatesListed outputs the fingerprints of the tunnel's active and of its
// archived certificates, read after any change to dependsOn.
func certificatesListed(dependsOn string) string {
	return `
data "anthropic_beta_tunnel_certificates" "active" {
  tunnel_id  = anthropic_beta_tunnel.test.id
  depends_on = [` + dependsOn + `]
}

data "anthropic_beta_tunnel_certificates" "all" {
  tunnel_id        = anthropic_beta_tunnel.test.id
  include_archived = true
  depends_on       = [` + dependsOn + `]
}

output "active" {
  value = join(",", sort(data.anthropic_beta_tunnel_certificates.active.items[*].fingerprint))
}

output "archived" {
  value = join(",", sort([for c in data.anthropic_beta_tunnel_certificates.all.items : c.fingerprint if c.archived_at != null]))
}
`
}
