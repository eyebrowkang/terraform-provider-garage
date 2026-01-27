// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &BucketResource{}
var _ resource.ResourceWithImportState = &BucketResource{}

func NewBucketResource() resource.Resource {
	return &BucketResource{}
}

// BucketResource defines the resource implementation.
type BucketResource struct {
	client *client.Client
}

// BucketResourceModel describes the resource data model.
type BucketResourceModel struct {
	ID            types.String `tfsdk:"id"`
	GlobalAlias   types.String `tfsdk:"global_alias"`
	LocalAlias    types.Object `tfsdk:"local_alias"`
	Quotas        types.Object `tfsdk:"quotas"`
	Website       types.Object `tfsdk:"website"`
	GlobalAliases types.Set    `tfsdk:"global_aliases"`
	Created       types.String `tfsdk:"created"`
	Objects       types.Int64  `tfsdk:"objects"`
	Bytes         types.Int64  `tfsdk:"bytes"`
}

func (r *BucketResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (r *BucketResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Garage bucket.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Bucket ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"global_alias": schema.StringAttribute{
				MarkdownDescription: "Create the bucket with a global alias (create-only).",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"local_alias": schema.SingleNestedAttribute{
				MarkdownDescription: "Create the bucket with a local alias (create-only).",
				Optional:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						MarkdownDescription: "Access key ID to attach the local alias to.",
						Required:            true,
					},
					"alias": schema.StringAttribute{
						MarkdownDescription: "Local alias value.",
						Required:            true,
					},
					"permissions": schema.SingleNestedAttribute{
						MarkdownDescription: "Permissions granted to the access key for this bucket.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"owner": schema.BoolAttribute{Optional: true},
							"read":  schema.BoolAttribute{Optional: true},
							"write": schema.BoolAttribute{Optional: true},
						},
					},
				},
			},
			"quotas": schema.SingleNestedAttribute{
				MarkdownDescription: "Bucket quotas. max_size and max_objects must be set together; set both to null or set quotas = null to clear.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"max_size":    schema.Int64Attribute{Optional: true},
					"max_objects": schema.Int64Attribute{Optional: true},
				},
			},
			"website": schema.SingleNestedAttribute{
				MarkdownDescription: "Bucket website configuration. When enabled is true, index_document is required. When enabled is false, index_document and error_document must be null.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"enabled":        schema.BoolAttribute{Required: true},
					"index_document": schema.StringAttribute{Optional: true},
					"error_document": schema.StringAttribute{Optional: true},
				},
			},
			"global_aliases": schema.SetAttribute{
				MarkdownDescription: "Global aliases currently attached to the bucket.",
				Computed:            true,
				ElementType:         types.StringType,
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

func (r *BucketResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *BucketResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BucketResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := client.CreateBucketRequest{}
	if !plan.GlobalAlias.IsNull() && !plan.GlobalAlias.IsUnknown() {
		payload.GlobalAlias = plan.GlobalAlias.ValueString()
	}

	localAliasPayload, ok := buildLocalAliasPayload(ctx, plan.LocalAlias, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if ok {
		payload.LocalAlias = localAliasPayload
	}

	result, err := r.client.CreateBucket(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create bucket: %s", err))
		return
	}

	state, diagErr := bucketStateFromInfo(ctx, plan, result)
	resp.Diagnostics.Append(diagErr...)
	if resp.Diagnostics.HasError() {
		return
	}

	if shouldUpdateQuotas(plan.Quotas, state.Quotas) || shouldUpdateWebsite(plan.Website, state.Website) {
		updatePayload, ok := buildBucketUpdatePayload(ctx, plan, state, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		if ok {
			updated, err := r.client.UpdateBucket(ctx, result.ID, updatePayload)
			if err != nil {
				resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update bucket after creation: %s", err))
				return
			}
			state, diagErr = bucketStateFromInfo(ctx, plan, updated)
			resp.Diagnostics.Append(diagErr...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *BucketResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.GetBucketInfo(ctx, state.ID.ValueString(), "", "")
	if err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read bucket: %s", err))
		return
	}

	updated, diagErr := bucketStateFromInfo(ctx, state, result)
	resp.Diagnostics.Append(diagErr...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

func (r *BucketResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan BucketResourceModel
	var state BucketResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !shouldUpdateQuotas(plan.Quotas, state.Quotas) && !shouldUpdateWebsite(plan.Website, state.Website) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	payload, ok := buildBucketUpdatePayload(ctx, plan, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !ok {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	updated, err := r.client.UpdateBucket(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update bucket: %s", err))
		return
	}

	newState, diagErr := bucketStateFromInfo(ctx, plan, updated)
	resp.Diagnostics.Append(diagErr...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *BucketResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteBucket(ctx, state.ID.ValueString()); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete bucket: %s", err))
	}
}

func (r *BucketResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func buildLocalAliasPayload(ctx context.Context, obj types.Object, diags *diag.Diagnostics) (*client.CreateBucketLocalAlias, bool) {
	if obj.IsNull() || obj.IsUnknown() {
		return nil, false
	}

	var localAlias LocalAliasModel
	*diags = append(*diags, objectToStruct(ctx, obj, &localAlias)...)
	if diags.HasError() {
		return nil, false
	}

	if localAlias.AccessKeyID.IsNull() || localAlias.AccessKeyID.IsUnknown() || localAlias.Alias.IsNull() || localAlias.Alias.IsUnknown() {
		diags.AddError("Invalid local_alias", "local_alias requires access_key_id and alias.")
		return nil, false
	}

	payload := &client.CreateBucketLocalAlias{
		AccessKeyID: localAlias.AccessKeyID.ValueString(),
		Alias:       localAlias.Alias.ValueString(),
	}

	if !localAlias.Permissions.IsNull() && !localAlias.Permissions.IsUnknown() {
		permPayload, ok := buildPermissionsPayload(ctx, localAlias.Permissions, diags)
		if diags.HasError() {
			return nil, false
		}
		if ok {
			payload.Allow = permPayload
		}
	}

	return payload, true
}

func buildPermissionsPayload(ctx context.Context, obj types.Object, diags *diag.Diagnostics) (*client.BucketKeyPerm, bool) {
	if obj.IsNull() || obj.IsUnknown() {
		return nil, false
	}

	var perm BucketPermissionsModel
	*diags = append(*diags, objectToStruct(ctx, obj, &perm)...)
	if diags.HasError() {
		return nil, false
	}

	payload := &client.BucketKeyPerm{}
	hasValues := false
	if !perm.Owner.IsNull() && !perm.Owner.IsUnknown() {
		v := perm.Owner.ValueBool()
		payload.Owner = &v
		hasValues = true
	}
	if !perm.Read.IsNull() && !perm.Read.IsUnknown() {
		v := perm.Read.ValueBool()
		payload.Read = &v
		hasValues = true
	}
	if !perm.Write.IsNull() && !perm.Write.IsUnknown() {
		v := perm.Write.ValueBool()
		payload.Write = &v
		hasValues = true
	}

	if !hasValues {
		return nil, false
	}
	return payload, true
}

func bucketStateFromInfo(ctx context.Context, previous BucketResourceModel, info *client.BucketInfo) (BucketResourceModel, diag.Diagnostics) {
	state := previous
	state.ID = types.StringValue(info.ID)
	state.Created = types.StringValue(info.Created)
	state.Objects = types.Int64Value(info.Objects)
	state.Bytes = types.Int64Value(info.Bytes)

	aliases, diags := types.SetValueFrom(ctx, types.StringType, info.GlobalAliases)
	if diags.HasError() {
		return state, diags
	}
	state.GlobalAliases = aliases

	quotasObj, qDiags := bucketQuotasObjectValue(info.Quotas)
	diags.Append(qDiags...)
	if diags.HasError() {
		return state, diags
	}
	if previous.Quotas.IsNull() && info.Quotas.MaxSize == nil && info.Quotas.MaxObjects == nil {
		state.Quotas = types.ObjectNull(bucketQuotaAttrTypes)
	} else {
		state.Quotas = quotasObj
	}

	websiteObj, wDiags := bucketWebsiteObjectValue(info.WebsiteAccess, info.WebsiteConfig)
	diags.Append(wDiags...)
	if diags.HasError() {
		return state, diags
	}
	if previous.Website.IsNull() && !info.WebsiteAccess && info.WebsiteConfig == nil {
		state.Website = types.ObjectNull(bucketWebsiteAttrTypes)
	} else {
		state.Website = websiteObj
	}

	return state, diags
}

func buildBucketUpdatePayload(ctx context.Context, plan BucketResourceModel, state BucketResourceModel, diags *diag.Diagnostics) (client.UpdateBucketRequest, bool) {
	payload := client.UpdateBucketRequest{}
	hasChanges := false

	if shouldUpdateQuotas(plan.Quotas, state.Quotas) {
		if plan.Quotas.IsNull() {
			payload.Quotas = &client.UpdateBucketQuotas{MaxSize: nil, MaxObjects: nil}
			hasChanges = true
		} else if !plan.Quotas.IsUnknown() {
			var quotas BucketQuotasModel
			*diags = append(*diags, objectToStruct(ctx, plan.Quotas, &quotas)...)
			if diags.HasError() {
				return payload, false
			}
			if err := validateBucketQuotas(quotas, diags); err {
				return payload, false
			}
			payload.Quotas = &client.UpdateBucketQuotas{
				MaxSize:    int64ValueOrNil(quotas.MaxSize),
				MaxObjects: int64ValueOrNil(quotas.MaxObjects),
			}
			hasChanges = true
		}
	}

	if shouldUpdateWebsite(plan.Website, state.Website) {
		if plan.Website.IsNull() {
			payload.WebsiteAccess = &client.UpdateBucketWebsite{Enabled: false}
			hasChanges = true
		} else if !plan.Website.IsUnknown() {
			var website BucketWebsiteModel
			*diags = append(*diags, objectToStruct(ctx, plan.Website, &website)...)
			if diags.HasError() {
				return payload, false
			}
			if err := validateBucketWebsite(website, diags); err {
				return payload, false
			}
			payload.WebsiteAccess = &client.UpdateBucketWebsite{
				Enabled:       website.Enabled.ValueBool(),
				IndexDocument: stringValueOrNil(website.IndexDocument),
				ErrorDocument: stringValueOrNil(website.ErrorDocument),
			}
			hasChanges = true
		}
	}

	if !hasChanges {
		return payload, false
	}
	return payload, true
}

func validateBucketQuotas(quotas BucketQuotasModel, diags *diag.Diagnostics) bool {
	maxSize := quotas.MaxSize
	maxObjects := quotas.MaxObjects

	if maxSize.IsUnknown() || maxObjects.IsUnknown() {
		diags.AddError("Invalid quotas", "max_size and max_objects must both be known or omitted.")
		return true
	}

	if maxSize.IsNull() && maxObjects.IsNull() {
		return false
	}

	if maxSize.IsNull() || maxObjects.IsNull() {
		diags.AddError("Invalid quotas", "max_size and max_objects must both be set, or both be null to clear quotas.")
		return true
	}

	return false
}

func validateBucketWebsite(website BucketWebsiteModel, diags *diag.Diagnostics) bool {
	if website.Enabled.IsUnknown() || website.Enabled.IsNull() {
		diags.AddError("Invalid website", "website.enabled must be set.")
		return true
	}

	enabled := website.Enabled.ValueBool()
	if enabled {
		if website.IndexDocument.IsNull() || website.IndexDocument.IsUnknown() {
			diags.AddError("Invalid website", "website.index_document must be set when enabled is true.")
			return true
		}
		return false
	}

	if !website.IndexDocument.IsNull() && !website.IndexDocument.IsUnknown() {
		diags.AddError("Invalid website", "website.index_document must be null when enabled is false.")
		return true
	}
	if !website.ErrorDocument.IsNull() && !website.ErrorDocument.IsUnknown() {
		diags.AddError("Invalid website", "website.error_document must be null when enabled is false.")
		return true
	}

	return false
}

func shouldUpdateQuotas(plan types.Object, state types.Object) bool {
	if plan.IsUnknown() {
		return false
	}
	return !plan.Equal(state)
}

func shouldUpdateWebsite(plan types.Object, state types.Object) bool {
	if plan.IsUnknown() {
		return false
	}
	return !plan.Equal(state)
}
