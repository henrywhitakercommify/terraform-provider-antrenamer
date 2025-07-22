// Copyright (c) HashiCorp, Inc.

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccReplaceDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing
			{
				Config: testAccReplaceDataSource,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.antrenamer_replace.test",
						tfjsonpath.New("output"),
						knownvalue.StringExact("cosmos-uks-bongo"),
					),
				},
			},
			{
				Config: testAccReplaceNoMatchDataSource,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.antrenamer_replace.test",
						tfjsonpath.New("output"),
						knownvalue.StringExact("apples-uks-bongo"),
					),
				},
			},
			{
				Config: testAccReplaceMultiReplacementDataSource,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.antrenamer_replace.test",
						tfjsonpath.New("output"),
						knownvalue.StringExact("fdfpuksbongo"),
					),
				},
			},
		},
	})
}

const (
	testAccReplaceDataSource = `
data "antrenamer_replace" "test" {
  input = "cospos-uks-bongo"
	resource_type = "cosmos"
}
`

	testAccReplaceNoMatchDataSource = `
data "antrenamer_replace" "test" {
	input = "apples-uks-bongo"
	resource_type = "apples"
}
	`

	testAccReplaceMultiReplacementDataSource = `
data "antrenamer_replace" "test" {
	input = "fdfp-uks-bongo"
	resource_type = "fdfp"
}
	`
)
