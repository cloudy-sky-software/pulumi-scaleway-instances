package gen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cloudy-sky-software/pulumi-provider-framework/openapi"
)

func TestPulumiSchema(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "cmd", "pulumi-gen-scaleway-instances", "openapi.yml"))
	if err != nil {
		t.Fatalf("Failed reading openapi.yml: %v", err)
	}

	oaSpec := openapi.GetOpenAPISpec(b)

	spec, _, _ := PulumiSchema(oaSpec)
	var cs struct {
		RootNamespace     string            `json:"rootNamespace"`
		Namespaces        map[string]string `json:"namespaces"`
		PackageReferences map[string]string `json:"packageReferences"`
	}
	if err := json.Unmarshal(spec.Language["csharp"], &cs); err != nil {
		t.Fatal(err)
	}
	if cs.RootNamespace != "CloudySkySoftware.Pulumi" || cs.Namespaces[packageName] != "ScalewayInstances" || cs.PackageReferences["Pulumi"] != "3.*" {
		t.Fatalf("unexpected .NET package metadata: %+v", cs)
	}
}
