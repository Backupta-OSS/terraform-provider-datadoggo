package provider

import (
	"context"
	"testing"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestDatadogProviderMetadata(t *testing.T) {
	p := &DatadogProvider{version: "test"}
	req := fwprovider.MetadataRequest{}
	resp := &fwprovider.MetadataResponse{}
	p.Metadata(context.Background(), req, resp)
	if resp.TypeName != "datadoggo" {
		t.Errorf("expected TypeName 'datadoggo', got %q", resp.TypeName)
	}
	if resp.Version != "test" {
		t.Errorf("expected Version 'test', got %q", resp.Version)
	}
}

func TestDatadogProviderSchema(t *testing.T) {
	p := &DatadogProvider{}
	req := fwprovider.SchemaRequest{}
	resp := &fwprovider.SchemaResponse{}
	p.Schema(context.Background(), req, resp)

	attrs := resp.Schema.Attributes
	for _, name := range []string{"api_key", "app_key", "api_url", "validate"} {
		if _, ok := attrs[name]; !ok {
			t.Errorf("expected attribute %q in provider schema", name)
		}
	}
}

func TestDatadogProviderResources(t *testing.T) {
	p := &DatadogProvider{}
	resources := p.Resources(context.Background())
	if len(resources) != 2 {
		t.Errorf("expected 2 resources, got %d", len(resources))
	}
}

func TestDatadogProviderDataSources(t *testing.T) {
	p := &DatadogProvider{}
	dataSources := p.DataSources(context.Background())
	if len(dataSources) != 0 {
		t.Errorf("expected 0 data sources, got %d", len(dataSources))
	}
}

// ---------------------------------------------------------------------------
// Configure — api_url validation (T025, T026, T027)
// ---------------------------------------------------------------------------

// makeProviderConfigureRequest constructs a provider.ConfigureRequest with the
// given api_url value (empty string means null/unset) for Configure() unit tests.
func makeProviderConfigureRequest(t *testing.T, apiURL string) fwprovider.ConfigureRequest {
	return makeProviderConfigureRequestWithFederation(t, apiURL, "", "")
}

// makeProviderConfigureRequestWithFederation is makeProviderConfigureRequest with org_uuid and
// cloud_provider_type set (empty string means null/unset).
func makeProviderConfigureRequestWithFederation(t *testing.T, apiURL, orgUUID, cloudProviderType string) fwprovider.ConfigureRequest {
	t.Helper()
	p := &DatadogProvider{}
	schemaResp := &fwprovider.SchemaResponse{}
	p.Schema(context.Background(), fwprovider.SchemaRequest{}, schemaResp)

	optional := func(value string) tftypes.Value {
		if value == "" {
			return tftypes.NewValue(tftypes.String, nil)
		}
		return tftypes.NewValue(tftypes.String, value)
	}
	configVal := tftypes.NewValue(
		tftypes.Object{
			AttributeTypes: map[string]tftypes.Type{
				"api_key":             tftypes.String,
				"app_key":             tftypes.String,
				"api_url":             tftypes.String,
				"validate":            tftypes.Bool,
				"org_uuid":            tftypes.String,
				"cloud_provider_type": tftypes.String,
			},
		},
		map[string]tftypes.Value{
			"api_key":             tftypes.NewValue(tftypes.String, nil),
			"app_key":             tftypes.NewValue(tftypes.String, nil),
			"api_url":             optional(apiURL),
			"validate":            tftypes.NewValue(tftypes.Bool, nil),
			"org_uuid":            optional(orgUUID),
			"cloud_provider_type": optional(cloudProviderType),
		},
	)
	return fwprovider.ConfigureRequest{
		Config: tfsdk.Config{
			Raw:    configVal,
			Schema: schemaResp.Schema,
		},
	}
}

// TestConfigureInvalidAPIURLScheme verifies that Configure rejects api_url values
// that use a scheme other than http or https.
func TestConfigureInvalidAPIURLScheme(t *testing.T) {
	p := &DatadogProvider{}
	req := makeProviderConfigureRequest(t, "ftp://api.datadoghq.com")
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Error("expected error diagnostic for ftp:// scheme, got none")
	}
}

// TestConfigureInvalidAPIURLNoHost verifies that Configure rejects api_url values
// that have a valid scheme but an empty host.
func TestConfigureInvalidAPIURLNoHost(t *testing.T) {
	p := &DatadogProvider{}
	req := makeProviderConfigureRequest(t, "https://")
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Error("expected error diagnostic for empty host, got none")
	}
}

// TestConfigureInvalidAPIURLAPIPath verifies that Configure still rejects api_url
// values ending with /api/ (the original validation remains in place).
func TestConfigureInvalidAPIURLAPIPath(t *testing.T) {
	p := &DatadogProvider{}
	req := makeProviderConfigureRequest(t, "https://api.datadoghq.com/api/")
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Error("expected error diagnostic for /api/ suffix, got none")
	}
}

// TestConfigureRejectsPartialWorkloadIdentity verifies that org_uuid without cloud_provider_type
// fails instead of silently falling back to key authentication.
func TestConfigureRejectsPartialWorkloadIdentity(t *testing.T) {
	p := &DatadogProvider{}
	req := makeProviderConfigureRequestWithFederation(t, "", "00000000-0000-0000-0000-000000000000", "")
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error when org_uuid is set without cloud_provider_type")
	}
}

// TestConfigureRejectsUnsupportedCloudProvider verifies that only aws is accepted today.
func TestConfigureRejectsUnsupportedCloudProvider(t *testing.T) {
	p := &DatadogProvider{}
	req := makeProviderConfigureRequestWithFederation(t, "", "00000000-0000-0000-0000-000000000000", "gcp")
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(context.Background(), req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for an unsupported cloud_provider_type")
	}
}

// TestAuthenticateCarriesTheRightCredentials verifies that a delegated client asks for a token and
// a key-based one keeps sending its keys.
func TestAuthenticateCarriesTheRightCredentials(t *testing.T) {
	keyed := &DatadogClients{APIKeys: map[string]datadog.APIKey{"apiKeyAuth": {Key: "k"}}}
	if _, ok := keyed.Authenticate(context.Background()).Value(datadog.ContextAPIKeys).(map[string]datadog.APIKey); !ok {
		t.Error("expected the API keys on the context when the provider is not delegated")
	}
	delegated := &DatadogClients{Delegated: true}
	ctx := delegated.Authenticate(context.Background())
	if _, ok := ctx.Value(datadog.ContextDelegatedToken).(*datadog.DelegatedTokenCredentials); !ok {
		t.Error("expected empty delegated token credentials on the context for the client to fill")
	}
	if ctx.Value(datadog.ContextAPIKeys) != nil {
		t.Error("expected no API keys on a delegated context")
	}
}

func TestAuthenticateSendsTheTokenRequestToTheOrgSite(t *testing.T) {
	delegated := &DatadogClients{Delegated: true, Site: "datadoghq.eu"}
	got, err := datadog.GetDelegatedTokenUrl(delegated.Authenticate(context.Background()))
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://api.datadoghq.eu/api/v2/delegated-token"; got != want {
		t.Errorf("token URL = %q, want %q", got, want)
	}
}
