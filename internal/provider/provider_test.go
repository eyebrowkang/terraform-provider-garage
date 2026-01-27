// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"testing"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories is used to instantiate a provider during acceptance testing.
// The factory function is called for each Terraform CLI command to create a provider
// server that the CLI can connect to and interact with.
//
//nolint:unused // referenced by acceptance tests
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"garage": providerserver.NewProtocol6WithError(New("test")()),
}

//nolint:unused // referenced by acceptance tests
func testAccPreCheck(t *testing.T) {
	t.Helper()

	if os.Getenv("GARAGE_ENDPOINT") == "" {
		t.Fatal("GARAGE_ENDPOINT must be set for acceptance tests")
	}
	if os.Getenv("GARAGE_TOKEN") == "" {
		t.Fatal("GARAGE_TOKEN must be set for acceptance tests")
	}
}

func TestProviderSchema(t *testing.T) {
	p := New("test")()

	schemaResp := &fwprovider.SchemaResponse{}
	p.Schema(context.Background(), fwprovider.SchemaRequest{}, schemaResp)

	attrs := schemaResp.Schema.Attributes

	optional := []string{"endpoint", "token", "insecure", "timeout"}

	for _, name := range optional {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("missing attribute %q", name)
			continue
		}
		if !attr.IsOptional() {
			t.Errorf("attribute %q should be optional", name)
		}
	}
}
