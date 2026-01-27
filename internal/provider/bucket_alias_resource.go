// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &BucketAliasResource{}
var _ resource.ResourceWithImportState = &BucketAliasResource{}

func NewBucketAliasResource() resource.Resource {
	return &BucketAliasResource{}
}

// BucketAliasResource defines the resource implementation.
type BucketAliasResource struct {
	client *client.Client
}

// BucketAliasResourceModel describes the resource data model.
type BucketAliasResourceModel struct {
	ID          types.String `tfsdk:"id"`
	BucketID    types.String `tfsdk:"bucket_id"`
	GlobalAlias types.String `tfsdk:"global_alias"`
	LocalAlias  types.String `tfsdk:"local_alias"`
	AccessKeyID types.String `tfsdk:"access_key_id"`
}

func (r *BucketAliasResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket_alias"
}

func (r *BucketAliasResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Garage bucket alias (global or local).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Alias ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"bucket_id": schema.StringAttribute{
				MarkdownDescription: "Bucket ID to attach the alias to.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"global_alias": schema.StringAttribute{
				MarkdownDescription: "Global alias value.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"local_alias": schema.StringAttribute{
				MarkdownDescription: "Local alias value.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_key_id": schema.StringAttribute{
				MarkdownDescription: "Access key ID for local aliases.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *BucketAliasResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *BucketAliasResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BucketAliasResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, aliasID := buildBucketAliasPayload(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.AddBucketAlias(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create bucket alias: %s", err))
		return
	}

	plan.ID = types.StringValue(aliasID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BucketAliasResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BucketAliasResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	info, err := r.client.GetBucketInfo(ctx, state.BucketID.ValueString(), "", "")
	if err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read bucket alias: %s", err))
		return
	}

	if state.GlobalAlias.IsNull() || state.GlobalAlias.IsUnknown() {
		if !aliasExistsLocal(info, state.AccessKeyID.ValueString(), state.LocalAlias.ValueString()) {
			resp.State.RemoveResource(ctx)
			return
		}
	} else {
		if !aliasExistsGlobal(info, state.GlobalAlias.ValueString()) {
			resp.State.RemoveResource(ctx)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *BucketAliasResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan BucketAliasResourceModel
	var state BucketAliasResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, aliasID := buildBucketAliasPayload(state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.RemoveBucketAlias(ctx, payload)
	if err != nil {
		var apiErr *client.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to remove bucket alias: %s", err))
			return
		}
	}

	payload, aliasID = buildBucketAliasPayload(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err = r.client.AddBucketAlias(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update bucket alias: %s", err))
		return
	}

	plan.ID = types.StringValue(aliasID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BucketAliasResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BucketAliasResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, _ := buildBucketAliasPayload(state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.RemoveBucketAlias(ctx, payload); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete bucket alias: %s", err))
	}
}

func (r *BucketAliasResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) < 3 {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format global:bucket_id:alias or local:bucket_id:access_key_id:alias.")
		return
	}

	if parts[0] == "global" && len(parts) == 3 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("bucket_id"), parts[1])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("global_alias"), parts[2])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
		return
	}
	if parts[0] == "local" && len(parts) == 4 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("bucket_id"), parts[1])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_key_id"), parts[2])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("local_alias"), parts[3])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
		return
	}

	resp.Diagnostics.AddError("Invalid import ID", "Expected format global:bucket_id:alias or local:bucket_id:access_key_id:alias.")
}

func buildBucketAliasPayload(model BucketAliasResourceModel, diags *diag.Diagnostics) (map[string]any, string) {
	bucketID := stringValueOrEmpty(model.BucketID)
	globalAlias := stringValueOrEmpty(model.GlobalAlias)
	localAlias := stringValueOrEmpty(model.LocalAlias)
	accessKeyID := stringValueOrEmpty(model.AccessKeyID)

	if globalAlias == "" && localAlias == "" {
		diags.AddError("Invalid alias configuration", "Either global_alias or local_alias must be set.")
		return nil, ""
	}
	if globalAlias != "" && localAlias != "" {
		diags.AddError("Invalid alias configuration", "Only one of global_alias or local_alias can be set.")
		return nil, ""
	}

	if localAlias != "" && accessKeyID == "" {
		diags.AddError("Invalid alias configuration", "access_key_id must be set when local_alias is used.")
		return nil, ""
	}

	payload := map[string]any{"bucketId": bucketID}
	if globalAlias != "" {
		payload["globalAlias"] = globalAlias
		return payload, fmt.Sprintf("global:%s:%s", bucketID, globalAlias)
	}

	payload["localAlias"] = localAlias
	payload["accessKeyId"] = accessKeyID
	return payload, fmt.Sprintf("local:%s:%s:%s", bucketID, accessKeyID, localAlias)
}

func aliasExistsGlobal(info *client.BucketInfo, alias string) bool {
	for _, existing := range info.GlobalAliases {
		if existing == alias {
			return true
		}
	}
	return false
}

func aliasExistsLocal(info *client.BucketInfo, accessKeyID string, alias string) bool {
	for _, key := range info.Keys {
		if key.AccessKeyID != accessKeyID {
			continue
		}
		for _, existing := range key.BucketLocalAliases {
			if existing == alias {
				return true
			}
		}
	}
	return false
}
