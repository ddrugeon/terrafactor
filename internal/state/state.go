// Package state list all related resource to terraform state file
/*
MIT License

Copyright 2022 - © David Drugeon-Hamon

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
)

const (
	// ManagedMode is the mode of resources managed by terraform, as opposed to data sources
	ManagedMode = "managed"

	supportedStateVersion = 4
)

// ErrEncryptedState is returned for a state file encrypted by OpenTofu
var ErrEncryptedState = errors.New("the state is encrypted by OpenTofu, decrypt it first with: tofu state pull > state.json")

// templateEscaper escapes the HCL template sequences, which %q leaves as is
var templateEscaper = strings.NewReplacer("${", "$${", "%{", "%%{")

// TerraformResourceValue represents one instance of a terraform resource. Attributes are
// not decoded: they are not needed and may hold secrets.
type TerraformResourceValue struct {
	// IndexKey is nil, a json.Number (count) or a string (for_each)
	IndexKey      any `json:"index_key"`
	SchemaVersion int `json:"schema_version"`
}

// TerraformResource represents terraform resource (or module).
type TerraformResource struct {
	Module    string                   `json:"module"`
	Mode      string                   `json:"mode"`
	Type      string                   `json:"type"`
	Name      string                   `json:"name"`
	Provider  string                   `json:"provider"`
	Instances []TerraformResourceValue `json:"instances"`
}

// TerraformState represents terraform state.
type TerraformState struct {
	Version          int                 `json:"version"`
	TerraformVersion string              `json:"terraform_version"`
	Serial           int                 `json:"serial"`
	Lineage          string              `json:"lineage"`
	Resources        []TerraformResource `json:"resources"`
}

func (resource TerraformResource) String() string {
	address := resource.Type + "." + resource.Name
	if resource.Module != "" {
		address = resource.Module + "." + address
	}

	return address
}

// InstanceAddresses returns the address of each instance, with its index if it has one.
// Keys are quoted for display, so control characters are escaped. An instance can have deposed
// objects, stored next to its current object with the same index key: it is returned once.
func (resource TerraformResource) InstanceAddresses() []string {
	addresses := make([]string, 0, len(resource.Instances))
	for _, instance := range resource.Instances {
		address := resource.String()
		switch key := instance.IndexKey.(type) {
		case json.Number:
			address += fmt.Sprintf("[%s]", key)
		case string:
			address += templateEscaper.Replace(fmt.Sprintf("[%q]", key))
		}
		addresses = append(addresses, address)
	}

	return slices.Compact(addresses)
}

// FromReader reads a terraform state (format version 4) from a reader.
func FromReader(reader io.Reader) (TerraformState, error) {
	document := struct {
		TerraformState
		EncryptedData json.RawMessage `json:"encrypted_data"`
	}{}
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()

	if err := decoder.Decode(&document); err != nil {
		return TerraformState{}, fmt.Errorf("invalid terraform state: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return TerraformState{}, errors.New("invalid terraform state: unexpected data after the JSON document")
	}
	if document.EncryptedData != nil {
		return TerraformState{}, ErrEncryptedState
	}
	if err := document.validate(); err != nil {
		return TerraformState{}, fmt.Errorf("invalid terraform state: %w", err)
	}

	return document.TerraformState, nil
}

// validate makes sure that everything the commands print is well-formed, as a state
// file can come from an untrusted source.
func (s TerraformState) validate() error {
	if s.Version != supportedStateVersion {
		return fmt.Errorf("unsupported format version %d, only version %d is supported", s.Version, supportedStateVersion)
	}
	if strings.ContainsFunc(s.TerraformVersion, unicode.IsControl) {
		return fmt.Errorf("invalid terraform version %q", s.TerraformVersion)
	}

	for _, resource := range s.Resources {
		address, err := ParseAddress(resource.String())
		if err != nil {
			return err
		}
		if address.Index != "" {
			return fmt.Errorf("unexpected index in resource name %q", resource.Name)
		}
		for _, instance := range resource.Instances {
			switch instance.IndexKey.(type) {
			case nil, string, json.Number:
			default:
				return fmt.Errorf("unsupported index key in %s", resource)
			}
		}
	}

	return nil
}

// ListResources returns the resources matching the filter.
func (s TerraformState) ListResources(filter ResourceFilter) []TerraformResource {
	output := []TerraformResource{}
	for _, resource := range s.Resources {
		if filter.Matches(resource) {
			output = append(output, resource)
		}
	}
	return output
}

// FindManagedResource returns the managed resource at this exact address. An address
// without module only designates a resource of the root module.
func (s TerraformState) FindManagedResource(location string) (TerraformResource, error) {
	address, err := ParseAddress(location)
	if err != nil {
		return TerraformResource{}, err
	}
	if address.Index != "" {
		return TerraformResource{}, fmt.Errorf("%s designates a single instance: only whole resources can be moved", location)
	}

	for _, resource := range s.Resources {
		if resource.Mode == ManagedMode && resource.String() == location {
			return resource, nil
		}
	}

	return TerraformResource{}, fmt.Errorf("no managed resource found at %s", location)
}

// GenerateMovedStatement generates terraform moved statement for a resource to a newLocation.
// The statement has no index on its source: terraform then moves every instance and keeps its key.
func GenerateMovedStatement(resource TerraformResource, newLocation string) (string, error) {
	address, err := ParseAddress(newLocation)
	if err != nil {
		return "", err
	}
	if address.Index != "" && !slices.Equal(resource.InstanceAddresses(), []string{resource.String()}) {
		return "", fmt.Errorf("%s uses count or for_each, so it cannot be moved to the single instance %s", resource, newLocation)
	}

	return fmt.Sprintf("moved {\n  from = %s\n  to   = %s\n}\n", resource, newLocation), nil
}
