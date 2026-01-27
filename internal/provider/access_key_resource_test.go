// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRawStringValue(t *testing.T) {
	tests := []struct {
		name    string
		input   types.String
		want    string
		wantSet bool
	}{
		{
			name:    "unknown",
			input:   types.StringUnknown(),
			wantSet: false,
		},
		{
			name:    "null",
			input:   types.StringNull(),
			want:    "null",
			wantSet: true,
		},
		{
			name:    "value",
			input:   types.StringValue("hello"),
			want:    "\"hello\"",
			wantSet: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := rawStringValue(tt.input)
			if ok != tt.wantSet {
				t.Fatalf("rawStringValue() ok = %v, want %v", ok, tt.wantSet)
			}
			if !tt.wantSet {
				return
			}
			if string(got) != tt.want {
				t.Fatalf("rawStringValue() = %q, want %q", string(got), tt.want)
			}
		})
	}
}
