package plugins

import "fmt"

// CapabilityDefinition describes a host contract independently from its implementation.
type CapabilityDefinition struct {
	Type       string
	Executable bool
	Required   map[string]FunctionSignature
}

// FunctionSignature is the low-level JSON ABI shape of one exported function.
type FunctionSignature struct {
	Parameters []string
	Results    []string
}

// Catalog is the host's closed list of understood capability versions.
type Catalog struct {
	definitions map[string]CapabilityDefinition
}

func NewCatalog() *Catalog {
	jsonCall := FunctionSignature{Parameters: []string{"i32", "i32"}, Results: []string{"i64"}}
	return &Catalog{definitions: map[string]CapabilityDefinition{
		SourceV1: {
			Type: SourceV1, Executable: true,
			Required: map[string]FunctionSignature{"validate": jsonCall, "fetch": jsonCall},
		},
		"processor/v1":   {Type: "processor/v1"},
		"recommender/v1": {Type: "recommender/v1"},
		"sink/v1":        {Type: "sink/v1"},
		"assessment/v1":  {Type: "assessment/v1"},
	}}
}

func (c *Catalog) Definition(capabilityType string) (CapabilityDefinition, bool) {
	definition, ok := c.definitions[capabilityType]
	return definition, ok
}

func (c *Catalog) Validate(manifest Manifest) error {
	for _, capability := range manifest.Capabilities {
		definition, ok := c.Definition(capability.Type)
		if !ok {
			return fmt.Errorf("unknown capability %q", capability.Type)
		}
		if !definition.Executable {
			return fmt.Errorf("capability %q is reserved but not executable", capability.Type)
		}
		for logicalName := range definition.Required {
			if capability.Entrypoints[logicalName] == "" {
				return fmt.Errorf("capability %q requires entrypoint %q", capability.Type, logicalName)
			}
		}
	}
	return nil
}
