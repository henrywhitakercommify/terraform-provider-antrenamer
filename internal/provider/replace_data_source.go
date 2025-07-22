// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type Rename struct {
	Resources    []string          `json:"resources"`
	Replacements map[string]string `json:"replacements"`
}

type Renames []Rename

func (r Renames) For(resource string) Rename {
	for _, rn := range r {
		if slices.Contains(rn.Resources, resource) {
			return rn
		}
	}
	return Rename{}
}

var (
	//go:embed renames.json
	renamesData string

	renames Renames
)

func init() {
	rns := Renames{}
	if err := json.Unmarshal([]byte(renamesData), &rns); err != nil {
		panic(fmt.Errorf("unmarhsal renames data: %w", err))
	}
	renames = rns
}

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &ReplaceDataSource{}

func NewReplaceDataSource() datasource.DataSource {
	return &ReplaceDataSource{}
}

// ReplaceDataSource defines the data source implementation.
type ReplaceDataSource struct{}

// ReplaceDataSourceModel describes the data source data model.
type ReplaceDataSourceModel struct {
	Input        types.String `tfsdk:"input"`
	ResourceType types.String `tfsdk:"resource_type"`
	Output       types.String `tfsdk:"output"`
}

func (d *ReplaceDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_replace"
}

func (d *ReplaceDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Replace data source replaces instances of resource names with their ANT equivalent",

		Attributes: map[string]schema.Attribute{
			"input": schema.StringAttribute{
				MarkdownDescription: "The input string to replace items in",
				Required:            true,
			},
			"resource_type": schema.StringAttribute{
				MarkdownDescription: "The resource name/key",
				Required:            true,
			},
			"output": schema.StringAttribute{
				MarkdownDescription: "The string after replacements have happened",
				Computed:            true,
			},
		},
	}
}

func (d *ReplaceDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
}

func (d *ReplaceDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ReplaceDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	rename := renames.For(data.ResourceType.ValueString())

	output := data.Input.ValueString()
	for prev, next := range rename.Replacements {
		output = strings.ReplaceAll(output, prev, next)
	}

	data.Output = types.StringValue(output)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
