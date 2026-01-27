// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &AccessKeyResource{}
var _ resource.ResourceWithImportState = &AccessKeyResource{}

func NewAccessKeyResource() resource.Resource {
	return &AccessKeyResource{}
}

// AccessKeyResource defines the resource implementation.
type AccessKeyResource struct {
	client *client.Client
}

// AccessKeyResourceModel describes the resource data model.
type AccessKeyResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Expiration      types.String `tfsdk:"expiration"`
	NeverExpires    types.Bool   `tfsdk:"never_expires"`
	CreateBucket    types.Bool   `tfsdk:"create_bucket"`
	SecretAccessKey types.String `tfsdk:"secret_access_key"`
	Created         types.String `tfsdk:"created"`
	Expired         types.Bool   `tfsdk:"expired"`
}

func (r *AccessKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_key"
}

func (r *AccessKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Garage access key.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Access key ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Human-friendly name for the access key. Omit to keep the remote value; set to null to clear.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"expiration": schema.StringAttribute{
				MarkdownDescription: "RFC3339 expiration timestamp. Omit to keep the remote value; set to null to clear. Conflicts with never_expires.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(
						path.MatchRoot("never_expires"),
					),
				},
			},
			"never_expires": schema.BoolAttribute{
				MarkdownDescription: "Set the access key to never expire.",
				Optional:            true,
				Computed:            true,
			},
			"create_bucket": schema.BoolAttribute{
				MarkdownDescription: "Whether the key can create buckets.",
				Optional:            true,
				Computed:            true,
			},
			"secret_access_key": schema.StringAttribute{
				MarkdownDescription: "Secret access key (only returned on creation).",
				Computed:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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

func (r *AccessKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AccessKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AccessKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !validateExpiration(plan.Expiration, plan.NeverExpires, &resp.Diagnostics) {
		return
	}

	payload := client.CreateKeyRequest{}
	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		payload.Name = plan.Name.ValueString()
	}
	if !plan.Expiration.IsNull() && !plan.Expiration.IsUnknown() {
		payload.Expiration = plan.Expiration.ValueString()
	}
	if !plan.NeverExpires.IsNull() && !plan.NeverExpires.IsUnknown() && plan.NeverExpires.ValueBool() {
		payload.NeverExpires = true
	}
	if !plan.CreateBucket.IsNull() && !plan.CreateBucket.IsUnknown() {
		if plan.CreateBucket.ValueBool() {
			payload.Allow = &client.KeyPerm{CreateBucket: true}
		} else {
			payload.Deny = &client.KeyPerm{CreateBucket: true}
		}
	}

	result, err := r.client.CreateKey(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create access key: %s", err))
		return
	}

	neverExpires := types.BoolValue(result.Expiration == nil)
	if !plan.NeverExpires.IsNull() && !plan.NeverExpires.IsUnknown() {
		neverExpires = types.BoolValue(plan.NeverExpires.ValueBool())
	}

	state := AccessKeyResourceModel{
		ID:              types.StringValue(result.AccessKeyID),
		Name:            types.StringValue(result.Name),
		Expiration:      stringPointerValue(result.Expiration),
		NeverExpires:    neverExpires,
		CreateBucket:    types.BoolValue(result.Permissions.CreateBucket),
		SecretAccessKey: stringPointerValue(result.SecretAccessKey),
		Created:         stringPointerValue(result.Created),
		Expired:         types.BoolValue(result.Expired),
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AccessKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AccessKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.GetKeyInfo(ctx, state.ID.ValueString(), "", false)
	if err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read access key: %s", err))
		return
	}

	secret := state.SecretAccessKey
	if result.SecretAccessKey != nil {
		secret = stringPointerValue(result.SecretAccessKey)
	}

	state.Name = types.StringValue(result.Name)
	state.Expiration = stringPointerValue(result.Expiration)
	state.NeverExpires = types.BoolValue(result.Expiration == nil)
	state.CreateBucket = types.BoolValue(result.Permissions.CreateBucket)
	state.SecretAccessKey = secret
	state.Created = stringPointerValue(result.Created)
	state.Expired = types.BoolValue(result.Expired)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AccessKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AccessKeyResourceModel
	var state AccessKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !validateExpiration(plan.Expiration, plan.NeverExpires, &resp.Diagnostics) {
		return
	}

	payload := client.UpdateKeyRequest{}
	hasChanges := false
	if !plan.Name.Equal(state.Name) {
		if value, ok := rawStringValue(plan.Name); ok {
			hasChanges = true
			payload.Name = value
		}
	}
	if !plan.Expiration.Equal(state.Expiration) {
		if value, ok := rawStringValue(plan.Expiration); ok {
			hasChanges = true
			payload.Expiration = value
		}
	}
	if !plan.NeverExpires.Equal(state.NeverExpires) {
		if !plan.NeverExpires.IsNull() && !plan.NeverExpires.IsUnknown() {
			hasChanges = true
			v := plan.NeverExpires.ValueBool()
			payload.NeverExpires = &v
		}
	}
	if !plan.CreateBucket.Equal(state.CreateBucket) {
		if !plan.CreateBucket.IsNull() && !plan.CreateBucket.IsUnknown() {
			hasChanges = true
			if plan.CreateBucket.ValueBool() {
				payload.Allow = &client.KeyPerm{CreateBucket: true}
			} else {
				payload.Deny = &client.KeyPerm{CreateBucket: true}
			}
		}
	}

	if !hasChanges {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	result, err := r.client.UpdateKey(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update access key: %s", err))
		return
	}

	secret := state.SecretAccessKey
	if result.SecretAccessKey != nil {
		secret = stringPointerValue(result.SecretAccessKey)
	}

	plan.ID = types.StringValue(result.AccessKeyID)
	plan.Name = types.StringValue(result.Name)
	plan.Expiration = stringPointerValue(result.Expiration)
	plan.CreateBucket = types.BoolValue(result.Permissions.CreateBucket)
	plan.SecretAccessKey = secret
	plan.Created = stringPointerValue(result.Created)
	plan.Expired = types.BoolValue(result.Expired)
	if plan.NeverExpires.IsNull() || plan.NeverExpires.IsUnknown() {
		plan.NeverExpires = types.BoolValue(result.Expiration == nil)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AccessKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AccessKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteKey(ctx, state.ID.ValueString()); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete access key: %s", err))
	}
}

func (r *AccessKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func validateExpiration(expiration types.String, neverExpires types.Bool, diags *diag.Diagnostics) bool {
	if !neverExpires.IsNull() && !neverExpires.IsUnknown() && neverExpires.ValueBool() {
		if !expiration.IsNull() && !expiration.IsUnknown() {
			diags.AddError("Invalid configuration", "expiration and never_expires cannot both be set.")
			return false
		}
		return true
	}

	if expiration.IsNull() || expiration.IsUnknown() {
		return true
	}

	_, err := time.Parse(time.RFC3339Nano, expiration.ValueString())
	if err != nil {
		diags.AddError("Invalid expiration", fmt.Sprintf("expiration must be a valid RFC3339 timestamp: %s", err))
		return false
	}
	return true
}

func rawStringValue(value types.String) (json.RawMessage, bool) {
	if value.IsUnknown() {
		return nil, false
	}
	if value.IsNull() {
		return json.RawMessage("null"), true
	}
	return json.RawMessage(strconv.Quote(value.ValueString())), true
}
