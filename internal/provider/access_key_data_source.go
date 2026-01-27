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
var _ datasource.DataSource = &AccessKeyDataSource{}

func NewAccessKeyDataSource() datasource.DataSource {
	return &AccessKeyDataSource{}
}

// AccessKeyDataSource defines the data source implementation.
type AccessKeyDataSource struct {
	client *client.Client
}

// AccessKeyDataSourceModel describes the data source data model.
type AccessKeyDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	AccessKeyID   types.String `tfsdk:"access_key_id"`
	Search        types.String `tfsdk:"search"`
	ShowSecretKey types.Bool   `tfsdk:"show_secret_key"`
	Name          types.String `tfsdk:"name"`
	Expiration    types.String `tfsdk:"expiration"`
	NeverExpires  types.Bool   `tfsdk:"never_expires"`
	CreateBucket  types.Bool   `tfsdk:"create_bucket"`
	SecretKey     types.String `tfsdk:"secret_access_key"`
	Created       types.String `tfsdk:"created"`
	Expired       types.Bool   `tfsdk:"expired"`
}

func (d *AccessKeyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_key"
}

func (d *AccessKeyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches information about an access key. One of access_key_id or search must be set.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Access key ID.",
				Computed:            true,
			},
			"access_key_id": schema.StringAttribute{
				MarkdownDescription: "Access key ID to look up.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.AtLeastOneOf(
						path.MatchRoot("access_key_id"),
						path.MatchRoot("search"),
					),
				},
			},
			"search": schema.StringAttribute{
				MarkdownDescription: "Search string for access key ID or name.",
				Optional:            true,
			},
			"show_secret_key": schema.BoolAttribute{
				MarkdownDescription: "Whether to request the secret access key.",
				Optional:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Key name.",
				Computed:            true,
			},
			"expiration": schema.StringAttribute{
				MarkdownDescription: "Expiration timestamp.",
				Computed:            true,
			},
			"never_expires": schema.BoolAttribute{
				MarkdownDescription: "Whether the key never expires.",
				Computed:            true,
			},
			"create_bucket": schema.BoolAttribute{
				MarkdownDescription: "Whether the key can create buckets.",
				Computed:            true,
			},
			"secret_access_key": schema.StringAttribute{
				MarkdownDescription: "Secret access key.",
				Computed:            true,
				Sensitive:           true,
			},
			"created": schema.StringAttribute{
				MarkdownDescription: "Creation timestamp.",
				Computed:            true,
			},
			"expired": schema.BoolAttribute{
				MarkdownDescription: "Whether the key is expired.",
				Computed:            true,
			},
		},
	}
}

func (d *AccessKeyDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *AccessKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AccessKeyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := stringValueOrEmpty(config.AccessKeyID)
	search := stringValueOrEmpty(config.Search)
	if id == "" && search == "" {
		resp.Diagnostics.AddError("Missing lookup", "Either access_key_id or search must be set.")
		return
	}

	showSecret := false
	if !config.ShowSecretKey.IsNull() && !config.ShowSecretKey.IsUnknown() {
		showSecret = config.ShowSecretKey.ValueBool()
	}

	result, err := d.client.GetKeyInfo(ctx, id, search, showSecret)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read access key: %s", err))
		return
	}

	state := AccessKeyDataSourceModel{
		ID:            types.StringValue(result.AccessKeyID),
		AccessKeyID:   types.StringValue(result.AccessKeyID),
		Search:        config.Search,
		ShowSecretKey: config.ShowSecretKey,
		Name:          types.StringValue(result.Name),
		Expiration:    stringPointerValue(result.Expiration),
		NeverExpires:  types.BoolValue(result.Expiration == nil),
		CreateBucket:  types.BoolValue(result.Permissions.CreateBucket),
		SecretKey:     stringPointerValue(result.SecretAccessKey),
		Created:       stringPointerValue(result.Created),
		Expired:       types.BoolValue(result.Expired),
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
