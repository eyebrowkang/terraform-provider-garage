// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &BucketDataSource{}

func NewBucketDataSource() datasource.DataSource {
	return &BucketDataSource{}
}

// BucketDataSource defines the data source implementation.
type BucketDataSource struct {
	client *client.Client
}

// BucketDataSourceModel describes the data source data model.
type BucketDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	BucketID      types.String `tfsdk:"bucket_id"`
	GlobalAlias   types.String `tfsdk:"global_alias"`
	Search        types.String `tfsdk:"search"`
	GlobalAliases types.Set    `tfsdk:"global_aliases"`
	Quotas        types.Object `tfsdk:"quotas"`
	Website       types.Object `tfsdk:"website"`
	Created       types.String `tfsdk:"created"`
	Objects       types.Int64  `tfsdk:"objects"`
	Bytes         types.Int64  `tfsdk:"bytes"`
}

func (d *BucketDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (d *BucketDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches information about a bucket. One of bucket_id, global_alias, or search must be set.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Bucket ID.",
				Computed:            true,
			},
			"bucket_id": schema.StringAttribute{
				MarkdownDescription: "Bucket ID to look up.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.AtLeastOneOf(
						path.MatchRoot("bucket_id"),
						path.MatchRoot("global_alias"),
						path.MatchRoot("search"),
					),
				},
			},
			"global_alias": schema.StringAttribute{
				MarkdownDescription: "Global alias to look up.",
				Optional:            true,
			},
			"search": schema.StringAttribute{
				MarkdownDescription: "Search string for bucket ID or alias.",
				Optional:            true,
			},
			"global_aliases": schema.SetAttribute{
				MarkdownDescription: "Global aliases for the bucket.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"quotas": schema.SingleNestedAttribute{
				MarkdownDescription: "Bucket quotas.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"max_size":    schema.Int64Attribute{Computed: true},
					"max_objects": schema.Int64Attribute{Computed: true},
				},
			},
			"website": schema.SingleNestedAttribute{
				MarkdownDescription: "Bucket website configuration.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"enabled":        schema.BoolAttribute{Computed: true},
					"index_document": schema.StringAttribute{Computed: true},
					"error_document": schema.StringAttribute{Computed: true},
				},
			},
			"created": schema.StringAttribute{
				MarkdownDescription: "Bucket creation timestamp.",
				Computed:            true,
			},
			"objects": schema.Int64Attribute{
				MarkdownDescription: "Number of objects in the bucket.",
				Computed:            true,
			},
			"bytes": schema.Int64Attribute{
				MarkdownDescription: "Total bytes used by objects in the bucket.",
				Computed:            true,
			},
		},
	}
}

func (d *BucketDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *BucketDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config BucketDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := stringValueOrEmpty(config.BucketID)
	alias := stringValueOrEmpty(config.GlobalAlias)
	search := stringValueOrEmpty(config.Search)
	if id == "" && alias == "" && search == "" {
		resp.Diagnostics.AddError("Missing lookup", "One of bucket_id, global_alias, or search must be set.")
		return
	}

	result, err := d.client.GetBucketInfo(ctx, id, alias, search)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read bucket: %s", err))
		return
	}

	aliases, diags := types.SetValueFrom(ctx, types.StringType, result.GlobalAliases)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	quotasObj, qDiags := bucketQuotasObjectValue(result.Quotas)
	resp.Diagnostics.Append(qDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	websiteObj, wDiags := bucketWebsiteObjectValue(result.WebsiteAccess, result.WebsiteConfig)
	resp.Diagnostics.Append(wDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := BucketDataSourceModel{
		ID:            types.StringValue(result.ID),
		BucketID:      config.BucketID,
		GlobalAlias:   config.GlobalAlias,
		Search:        config.Search,
		GlobalAliases: aliases,
		Quotas:        quotasObj,
		Website:       websiteObj,
		Created:       types.StringValue(result.Created),
		Objects:       types.Int64Value(result.Objects),
		Bytes:         types.Int64Value(result.Bytes),
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
