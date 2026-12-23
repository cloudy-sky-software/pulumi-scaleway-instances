// Copyright 2022, Cloudy Sky Software LLC.

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/cloudy-sky-software/pulumi-provider-framework/openapi"
	providerSchemaGen "github.com/cloudy-sky-software/pulumi-scaleway-instances/provider/pkg/gen"
)

//go:embed openapi.yml
var openapiDocBytes []byte

func main() {
	flag.Parse()
	if flag.NArg() != 1 || flag.Arg(0) != "schema" {
		fmt.Fprintf(os.Stderr, "Usage: %s schema\n", os.Args[0])
		os.Exit(2)
	}

	spec, metadata, doc := providerSchemaGen.PulumiSchema(openapi.GetOpenAPISpec(openapiDocBytes))
	spec.Version = ""
	schemaJSON, err := json.MarshalIndent(spec, "", "    ")
	if err != nil {
		panic(err)
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		panic(err)
	}
	if err := enc.Close(); err != nil {
		panic(err)
	}

	mustWriteFile("schema.json", schemaJSON)
	mustWriteFile("metadata.json", metadataJSON)
	mustWriteFile("openapi_generated.yml", buf.Bytes())
}

func mustWriteFile(filename string, contents []byte) {
	path := filepath.Join("provider", "cmd", "pulumi-resource-scaleway-instances", filename)
	//nolint:gosec // The generated public schema and metadata are checked into source control.
	if err := os.WriteFile(path, contents, 0644); err != nil {
		panic(err)
	}
}
