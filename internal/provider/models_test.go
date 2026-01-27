// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestStringPointerValue_Nil(t *testing.T) {
	result := stringPointerValue(nil)
	if !result.IsNull() {
		t.Errorf("expected null, got %v", result)
	}
}

func TestStringPointerValue_NonNil(t *testing.T) {
	s := "hello"
	result := stringPointerValue(&s)
	if result.IsNull() {
		t.Fatal("expected non-null value")
	}
	if result.ValueString() != "hello" {
		t.Errorf("expected %q, got %q", "hello", result.ValueString())
	}
}

func TestInt64PointerValue_Nil(t *testing.T) {
	result := int64PointerValue(nil)
	if !result.IsNull() {
		t.Errorf("expected null, got %v", result)
	}
}

func TestInt64PointerValue_NonNil(t *testing.T) {
	v := int64(42)
	result := int64PointerValue(&v)
	if result.IsNull() {
		t.Fatal("expected non-null value")
	}
	if result.ValueInt64() != 42 {
		t.Errorf("expected 42, got %d", result.ValueInt64())
	}
}

func TestBoolPointerValue_Nil(t *testing.T) {
	result := boolPointerValue(nil)
	if !result.IsNull() {
		t.Errorf("expected null, got %v", result)
	}
}

func TestBoolPointerValue_NonNil(t *testing.T) {
	v := true
	result := boolPointerValue(&v)
	if result.IsNull() {
		t.Fatal("expected non-null value")
	}
	if !result.ValueBool() {
		t.Error("expected true, got false")
	}
}

func TestStringValueOrEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input types.String
		want  string
	}{
		{"null", types.StringNull(), ""},
		{"unknown", types.StringUnknown(), ""},
		{"value", types.StringValue("test"), "test"},
		{"empty", types.StringValue(""), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stringValueOrEmpty(tt.input)
			if got != tt.want {
				t.Errorf("stringValueOrEmpty() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStringValueOrNil(t *testing.T) {
	tests := []struct {
		name    string
		input   types.String
		wantNil bool
		wantVal string
	}{
		{"null", types.StringNull(), true, ""},
		{"unknown", types.StringUnknown(), true, ""},
		{"value", types.StringValue("test"), false, "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stringValueOrNil(tt.input)
			if tt.wantNil {
				if got != nil {
					t.Errorf("expected nil, got %q", *got)
				}
			} else {
				if got == nil {
					t.Fatal("expected non-nil")
				}
				if *got != tt.wantVal {
					t.Errorf("got %q, want %q", *got, tt.wantVal)
				}
			}
		})
	}
}

func TestInt64ValueOrNil(t *testing.T) {
	tests := []struct {
		name    string
		input   types.Int64
		wantNil bool
		wantVal int64
	}{
		{"null", types.Int64Null(), true, 0},
		{"unknown", types.Int64Unknown(), true, 0},
		{"value", types.Int64Value(100), false, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := int64ValueOrNil(tt.input)
			if tt.wantNil {
				if got != nil {
					t.Errorf("expected nil, got %d", *got)
				}
			} else {
				if got == nil {
					t.Fatal("expected non-nil")
				}
				if *got != tt.wantVal {
					t.Errorf("got %d, want %d", *got, tt.wantVal)
				}
			}
		})
	}
}
