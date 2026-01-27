// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateBucketQuotas_BothNull(t *testing.T) {
	quotas := BucketQuotasModel{
		MaxSize:    types.Int64Null(),
		MaxObjects: types.Int64Null(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketQuotas(quotas, &diags)
	if hasError {
		t.Error("expected no error for both null")
	}
	if diags.HasError() {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateBucketQuotas_BothSet(t *testing.T) {
	quotas := BucketQuotasModel{
		MaxSize:    types.Int64Value(1000),
		MaxObjects: types.Int64Value(100),
	}
	var diags diag.Diagnostics
	hasError := validateBucketQuotas(quotas, &diags)
	if hasError {
		t.Error("expected no error for both set")
	}
	if diags.HasError() {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateBucketQuotas_OnlyMaxSize(t *testing.T) {
	quotas := BucketQuotasModel{
		MaxSize:    types.Int64Value(1000),
		MaxObjects: types.Int64Null(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketQuotas(quotas, &diags)
	if !hasError {
		t.Error("expected error when only max_size is set")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketQuotas_OnlyMaxObjects(t *testing.T) {
	quotas := BucketQuotasModel{
		MaxSize:    types.Int64Null(),
		MaxObjects: types.Int64Value(100),
	}
	var diags diag.Diagnostics
	hasError := validateBucketQuotas(quotas, &diags)
	if !hasError {
		t.Error("expected error when only max_objects is set")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketQuotas_Unknown(t *testing.T) {
	quotas := BucketQuotasModel{
		MaxSize:    types.Int64Unknown(),
		MaxObjects: types.Int64Value(100),
	}
	var diags diag.Diagnostics
	hasError := validateBucketQuotas(quotas, &diags)
	if !hasError {
		t.Error("expected error for unknown values")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketWebsite_EnabledWithIndex(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolValue(true),
		IndexDocument: types.StringValue("index.html"),
		ErrorDocument: types.StringNull(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if hasError {
		t.Error("expected no error for enabled with index")
	}
	if diags.HasError() {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateBucketWebsite_EnabledWithoutIndex(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolValue(true),
		IndexDocument: types.StringNull(),
		ErrorDocument: types.StringNull(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if !hasError {
		t.Error("expected error for enabled without index")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketWebsite_DisabledClean(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolValue(false),
		IndexDocument: types.StringNull(),
		ErrorDocument: types.StringNull(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if hasError {
		t.Error("expected no error for disabled with null documents")
	}
	if diags.HasError() {
		t.Errorf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateBucketWebsite_DisabledWithIndex(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolValue(false),
		IndexDocument: types.StringValue("index.html"),
		ErrorDocument: types.StringNull(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if !hasError {
		t.Error("expected error for disabled with index set")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketWebsite_DisabledWithError(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolValue(false),
		IndexDocument: types.StringNull(),
		ErrorDocument: types.StringValue("error.html"),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if !hasError {
		t.Error("expected error for disabled with error document set")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}

func TestValidateBucketWebsite_NullEnabled(t *testing.T) {
	website := BucketWebsiteModel{
		Enabled:       types.BoolNull(),
		IndexDocument: types.StringNull(),
		ErrorDocument: types.StringNull(),
	}
	var diags diag.Diagnostics
	hasError := validateBucketWebsite(website, &diags)
	if !hasError {
		t.Error("expected error for null enabled")
	}
	if !diags.HasError() {
		t.Error("expected diagnostics error")
	}
}
