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
var _ resource.Resource = &BucketKeyPermissionResource{}
var _ resource.ResourceWithImportState = &BucketKeyPermissionResource{}

func NewBucketKeyPermissionResource() resource.Resource {
	return &BucketKeyPermissionResource{}
}

// BucketKeyPermissionResource defines the resource implementation.
type BucketKeyPermissionResource struct {
	client *client.Client
}

// BucketKeyPermissionResourceModel describes the resource data model.
type BucketKeyPermissionResourceModel struct {
	ID          types.String `tfsdk:"id"`
	BucketID    types.String `tfsdk:"bucket_id"`
	AccessKeyID types.String `tfsdk:"access_key_id"`
	Permissions types.Object `tfsdk:"permissions"`
}

func (r *BucketKeyPermissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket_key_permission"
}

func (r *BucketKeyPermissionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages access key permissions on a bucket. This resource uses AllowBucketKey/DenyBucketKey semantics: true flags are allowed and false flags are denied.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Permission ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"bucket_id": schema.StringAttribute{
				MarkdownDescription: "Bucket ID.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_key_id": schema.StringAttribute{
				MarkdownDescription: "Access key ID.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"permissions": schema.SingleNestedAttribute{
				MarkdownDescription: "Permissions for the access key.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"owner": schema.BoolAttribute{Required: true},
					"read":  schema.BoolAttribute{Required: true},
					"write": schema.BoolAttribute{Required: true},
				},
			},
		},
	}
}

func (r *BucketKeyPermissionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *BucketKeyPermissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BucketKeyPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	perms, ok := decodeBucketPermissions(ctx, plan.Permissions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() || !ok {
		return
	}

	if err := r.applyBucketPermissions(ctx, plan.BucketID.ValueString(), plan.AccessKeyID.ValueString(), perms); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to set bucket permissions: %s", err))
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%s:%s", plan.BucketID.ValueString(), plan.AccessKeyID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BucketKeyPermissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BucketKeyPermissionResourceModel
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
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read bucket permissions: %s", err))
		return
	}

	var found *client.BucketKeyInfo
	for i := range info.Keys {
		if info.Keys[i].AccessKeyID == state.AccessKeyID.ValueString() {
			found = &info.Keys[i]
			break
		}
	}
	if found == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	permissionsObj, diagErr := bucketPermissionsObjectValue(found.Permissions)
	resp.Diagnostics.Append(diagErr...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Permissions = permissionsObj
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *BucketKeyPermissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan BucketKeyPermissionResourceModel
	var state BucketKeyPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.Permissions.Equal(state.Permissions) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	perms, ok := decodeBucketPermissions(ctx, plan.Permissions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() || !ok {
		return
	}

	if err := r.applyBucketPermissions(ctx, plan.BucketID.ValueString(), plan.AccessKeyID.ValueString(), perms); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update bucket permissions: %s", err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BucketKeyPermissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BucketKeyPermissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deny := BucketPermissionsModel{
		Owner: types.BoolValue(false),
		Read:  types.BoolValue(false),
		Write: types.BoolValue(false),
	}

	if err := r.applyBucketPermissions(ctx, state.BucketID.ValueString(), state.AccessKeyID.ValueString(), deny); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete bucket permissions: %s", err))
	}
}

func (r *BucketKeyPermissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format bucket_id:access_key_id.")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("bucket_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_key_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *BucketKeyPermissionResource) applyBucketPermissions(ctx context.Context, bucketID, accessKeyID string, perms BucketPermissionsModel) error {
	t := true

	allowPerm := client.BucketKeyPerm{}
	denyPerm := client.BucketKeyPerm{}
	hasAllow := false
	hasDeny := false

	if perms.Owner.ValueBool() {
		allowPerm.Owner = &t
		hasAllow = true
	} else {
		denyPerm.Owner = &t
		hasDeny = true
	}
	if perms.Read.ValueBool() {
		allowPerm.Read = &t
		hasAllow = true
	} else {
		denyPerm.Read = &t
		hasDeny = true
	}
	if perms.Write.ValueBool() {
		allowPerm.Write = &t
		hasAllow = true
	} else {
		denyPerm.Write = &t
		hasDeny = true
	}

	if hasAllow {
		payload := client.BucketKeyPermRequest{
			BucketID:    bucketID,
			AccessKeyID: accessKeyID,
			Permissions: allowPerm,
		}
		if _, err := r.client.AllowBucketKey(ctx, payload); err != nil {
			return err
		}
	}
	if hasDeny {
		payload := client.BucketKeyPermRequest{
			BucketID:    bucketID,
			AccessKeyID: accessKeyID,
			Permissions: denyPerm,
		}
		if _, err := r.client.DenyBucketKey(ctx, payload); err != nil {
			return err
		}
	}

	return nil
}

func decodeBucketPermissions(ctx context.Context, obj types.Object, diags *diag.Diagnostics) (BucketPermissionsModel, bool) {
	var perms BucketPermissionsModel
	*diags = append(*diags, objectToStruct(ctx, obj, &perms)...)
	if diags.HasError() {
		return perms, false
	}

	if perms.Owner.IsUnknown() || perms.Owner.IsNull() || perms.Read.IsUnknown() || perms.Read.IsNull() || perms.Write.IsUnknown() || perms.Write.IsNull() {
		diags.AddError("Invalid permissions", "owner, read, and write must be set.")
		return perms, false
	}

	return perms, true
}
