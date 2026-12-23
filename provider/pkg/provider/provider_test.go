// Copyright 2022, Cloudy Sky Software LLC.

package provider

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cloudy-sky-software/pulumi-provider-framework/openapi"
	"github.com/cloudy-sky-software/pulumi-provider-framework/state"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource/plugin"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
)

const testCreateJSONPayload = `{
	"name": "scw-reverent-chatterjee",
	"serverType": "GP1-S",
	"projectId": "65978379-535c-45a1-87be-92e4e3926db5",
	"volumes": [
		{
			"volumeType": "l_ssd",
			"newVolume": {
				"name": "boot",
				"imageLabel": "ubuntu_noble"
			}
		}
	],
	"zone": "fr-par-1"
}
`

func readFileFromProviderResourceDir(t *testing.T, filename string) []byte {
	t.Helper()

	b, err := os.ReadFile(filepath.Join("..", "..", "cmd", "pulumi-resource-scaleway-instances", filename))
	if err != nil {
		t.Fatalf("Failed reading openapi.yml: %v", err)
	}

	return b
}

func makeTestProvider(ctx context.Context, t *testing.T) pulumirpc.ResourceProviderServer {
	t.Helper()

	openapiBytes := readFileFromProviderResourceDir(t, "openapi_generated.yml")
	d := openapi.GetOpenAPISpec(openapiBytes)
	d.Servers[0].URL = "http://localhost:8080"
	openapiBytes, _ = d.MarshalJSON()

	pSchemaBytes := readFileFromProviderResourceDir(t, "schema.json")
	metadataBytes := readFileFromProviderResourceDir(t, "metadata.json")

	p, err := makeProvider(nil, "", "", pSchemaBytes, openapiBytes, metadataBytes)

	if err != nil {
		t.Fatalf("Could not create a provider instance: %v", err)
	}

	_, err = p.Configure(ctx, &pulumirpc.ConfigureRequest{
		Variables: map[string]string{"scaleway-instances:config:apiKey": "fakeapikey"},
	})

	if err != nil {
		t.Fatalf("Error configuring the provider: %v", err)
	}

	return p
}

func TestDiff(t *testing.T) {
	ctx := context.Background()

	p := makeTestProvider(ctx, t)

	const (
		nameKey = "name"
		zone    = "fr-par-1"
	)
	outputs := map[string]interface{}{nameKey: "Test", "zone": zone}
	inputs := resource.NewPropertyMapFromMap(outputs)
	olds, err := plugin.MarshalProperties(state.GetResourceState(outputs, inputs), state.DefaultMarshalOpts)
	require.NoError(t, err)
	oldInputs, err := plugin.MarshalProperties(inputs, state.DefaultMarshalOpts)
	require.NoError(t, err)

	// Diff compares OldInputs, not the checkpoint in Olds, with News.
	req := &pulumirpc.DiffRequest{
		Id:        "1cfcd1d3-82aa-46d5-b9cd-1682edf62f67",
		Urn:       "urn:pulumi:some-stack::some-project::scaleway-instances:servers:Server::someResourceName",
		Olds:      olds,
		OldInputs: oldInputs,
		News:      oldInputs,
	}
	resp, err := p.Diff(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, pulumirpc.DiffResponse_DIFF_NONE, resp.Changes)

	news := map[string]interface{}{nameKey: "Test2", "zone": zone}
	req.News, err = plugin.MarshalProperties(resource.NewPropertyMapFromMap(news), state.DefaultMarshalOpts)
	require.NoError(t, err)
	resp, err = p.Diff(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, pulumirpc.DiffResponse_DIFF_SOME, resp.Changes)
	assert.Equal(t, []string{nameKey}, resp.Diffs)
	assert.Empty(t, resp.Replaces)
}

func TestCreate(t *testing.T) {
	ctx := context.Background()

	var inputs map[string]interface{}
	if err := json.Unmarshal([]byte(testCreateJSONPayload), &inputs); err != nil {
		t.Fatal("Failed to unmarshal test payload")
	}

	p := makeTestProvider(ctx, t)

	inputProperties, err := plugin.MarshalProperties(resource.NewPropertyMapFromMap(inputs), state.DefaultMarshalOpts)
	require.NoError(t, err)

	_, err = p.Create(ctx, &pulumirpc.CreateRequest{
		Urn:        "urn:pulumi:dev::scaleway-instances-ts::scaleway-instances:servers:Server::testServer",
		Properties: inputProperties,
	})

	// The request must pass schema validation and reach the local transport.
	require.ErrorContains(t, err, "connect: connection refused")
}
