// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-garage/internal/client"
)

// Ensure GarageProvider satisfies framework interfaces.
var _ provider.Provider = &GarageProvider{}

// GarageProvider defines the provider implementation.
type GarageProvider struct {
	version string
}

// GarageProviderModel describes the provider data model.
type GarageProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	Insecure types.Bool   `tfsdk:"insecure"`
	Timeout  types.String `tfsdk:"timeout"`
}

func (p *GarageProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "garage"
	resp.Version = p.version
}

func (p *GarageProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Terraform provider for the Garage admin API. Supports access keys, buckets, bucket aliases, and bucket key permissions; other admin endpoints are not exposed.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Garage admin API endpoint (e.g. https://garage.example.com). Can also be set with GARAGE_ENDPOINT.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "Garage admin API token. Can also be set with GARAGE_TOKEN.",
				Optional:            true,
				Sensitive:           true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Skip TLS verification. Can also be set with GARAGE_INSECURE.",
				Optional:            true,
			},
			"timeout": schema.StringAttribute{
				MarkdownDescription: "HTTP client timeout duration (e.g. 30s). Can also be set with GARAGE_TIMEOUT.",
				Optional:            true,
			},
		},
	}
}

func (p *GarageProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data GarageProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := strings.TrimSpace(envOrValue(data.Endpoint, "GARAGE_ENDPOINT"))
	token := strings.TrimSpace(envOrValue(data.Token, "GARAGE_TOKEN"))
	insecure := boolEnvOrValue(data.Insecure, "GARAGE_INSECURE", resp)
	timeout := durationEnvOrValue(data.Timeout, "GARAGE_TIMEOUT", resp)
	if resp.Diagnostics.HasError() {
		return
	}

	if endpoint == "" {
		resp.Diagnostics.AddError("Missing Garage endpoint", "The provider requires an endpoint. Set endpoint in the provider configuration or GARAGE_ENDPOINT.")
		return
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing Garage token", "The provider requires an admin token. Set token in the provider configuration or GARAGE_TOKEN.")
		return
	}

	clientCfg := client.Config{
		Endpoint:  endpoint,
		Token:     token,
		Insecure:  insecure,
		Timeout:   timeout,
		UserAgent: fmt.Sprintf("terraform-provider-garage/%s", p.version),
	}

	apiClient, err := client.New(clientCfg)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create API client", err.Error())
		return
	}

	resp.DataSourceData = apiClient
	resp.ResourceData = apiClient
}

func (p *GarageProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAccessKeyResource,
		NewBucketResource,
		NewBucketAliasResource,
		NewBucketKeyPermissionResource,
	}
}

func (p *GarageProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAccessKeyDataSource,
		NewBucketDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &GarageProvider{version: version}
	}
}

func envOrValue(value types.String, envKey string) string {
	if !value.IsNull() && !value.IsUnknown() {
		return value.ValueString()
	}
	return os.Getenv(envKey)
}

func boolEnvOrValue(value types.Bool, envKey string, resp *provider.ConfigureResponse) bool {
	if !value.IsNull() && !value.IsUnknown() {
		return value.ValueBool()
	}
	env := strings.TrimSpace(os.Getenv(envKey))
	if env == "" {
		return false
	}
	parsed, err := strconv.ParseBool(env)
	if err != nil {
		resp.Diagnostics.AddError("Invalid boolean", fmt.Sprintf("%s must be a valid boolean: %s", envKey, err))
		return false
	}
	return parsed
}

func durationEnvOrValue(value types.String, envKey string, resp *provider.ConfigureResponse) time.Duration {
	if !value.IsNull() && !value.IsUnknown() {
		duration, err := time.ParseDuration(value.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid timeout", fmt.Sprintf("timeout must be a valid duration: %s", err))
			return 0
		}
		return duration
	}

	env := strings.TrimSpace(os.Getenv(envKey))
	if env == "" {
		return 0
	}
	duration, err := time.ParseDuration(env)
	if err != nil {
		resp.Diagnostics.AddError("Invalid timeout", fmt.Sprintf("GARAGE_TIMEOUT must be a valid duration: %s", err))
		return 0
	}
	return duration
}
