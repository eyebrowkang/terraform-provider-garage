// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

var (
	bucketQuotaAttrTypes = map[string]attr.Type{
		"max_size":    types.Int64Type,
		"max_objects": types.Int64Type,
	}
	bucketWebsiteAttrTypes = map[string]attr.Type{
		"enabled":        types.BoolType,
		"index_document": types.StringType,
		"error_document": types.StringType,
	}
	bucketPermAttrTypes = map[string]attr.Type{
		"owner": types.BoolType,
		"read":  types.BoolType,
		"write": types.BoolType,
	}
	localAliasAttrTypes = map[string]attr.Type{
		"access_key_id": types.StringType,
		"alias":         types.StringType,
		"permissions":   types.ObjectType{AttrTypes: bucketPermAttrTypes},
	}
)

type BucketQuotasModel struct {
	MaxSize    types.Int64 `tfsdk:"max_size"`
	MaxObjects types.Int64 `tfsdk:"max_objects"`
}

type BucketWebsiteModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	IndexDocument types.String `tfsdk:"index_document"`
	ErrorDocument types.String `tfsdk:"error_document"`
}

type BucketPermissionsModel struct {
	Owner types.Bool `tfsdk:"owner"`
	Read  types.Bool `tfsdk:"read"`
	Write types.Bool `tfsdk:"write"`
}

type LocalAliasModel struct {
	AccessKeyID types.String `tfsdk:"access_key_id"`
	Alias       types.String `tfsdk:"alias"`
	Permissions types.Object `tfsdk:"permissions"`
}

func bucketQuotasObjectValue(quotas client.BucketQuotas) (types.Object, diag.Diagnostics) {
	values := map[string]attr.Value{
		"max_size":    int64PointerValue(quotas.MaxSize),
		"max_objects": int64PointerValue(quotas.MaxObjects),
	}
	return types.ObjectValue(bucketQuotaAttrTypes, values)
}

func bucketWebsiteObjectValue(access bool, cfg *client.BucketWebsiteConfig) (types.Object, diag.Diagnostics) {
	index := (*string)(nil)
	errorDoc := (*string)(nil)
	if cfg != nil {
		index = cfg.IndexDocument
		errorDoc = cfg.ErrorDocument
	}

	values := map[string]attr.Value{
		"enabled":        types.BoolValue(access),
		"index_document": stringPointerValue(index),
		"error_document": stringPointerValue(errorDoc),
	}
	return types.ObjectValue(bucketWebsiteAttrTypes, values)
}

func bucketPermissionsObjectValue(perms client.BucketKeyPerm) (types.Object, diag.Diagnostics) {
	values := map[string]attr.Value{
		"owner": boolPointerValue(perms.Owner),
		"read":  boolPointerValue(perms.Read),
		"write": boolPointerValue(perms.Write),
	}
	return types.ObjectValue(bucketPermAttrTypes, values)
}

func stringPointerValue(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(*value)
}

func int64PointerValue(value *int64) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*value)
}

func boolPointerValue(value *bool) types.Bool {
	if value == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*value)
}

func objectToStruct[T any](ctx context.Context, obj types.Object, target *T) diag.Diagnostics {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}
	return obj.As(ctx, target, basetypes.ObjectAsOptions{})
}

func stringValueOrEmpty(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func boolValueOrFalse(value types.Bool) bool {
	if value.IsNull() || value.IsUnknown() {
		return false
	}
	return value.ValueBool()
}

func int64ValueOrZero(value types.Int64) int64 {
	if value.IsNull() || value.IsUnknown() {
		return 0
	}
	return value.ValueInt64()
}

func stringValueOrNil(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	val := value.ValueString()
	return &val
}

func boolValueOrNil(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	val := value.ValueBool()
	return &val
}

func int64ValueOrNil(value types.Int64) *int64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	val := value.ValueInt64()
	return &val
}
