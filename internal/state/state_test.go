/*
MIT License

# Copyright 2022 - © David Drugeon-Hamon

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
package state_test

import (
	"bytes"
	"strings"
	"testing"
	"unicode"

	"github.com/ddrugeon/terrafactor/internal/state"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromReader(t *testing.T) {
	t.Run("Neither resource nor outputs in state file", func(t *testing.T) {
		got, err := state.FromReader(strings.NewReader(`{"terraform_version": "1.1.9", "version": 4, "lineage": "1681d92d-0964-f5eb-73d4-6e2dfa00baca"}`))
		require.NoError(t, err)
		wanted := state.TerraformState{Version: 4, TerraformVersion: "1.1.9", Lineage: "1681d92d-0964-f5eb-73d4-6e2dfa00baca"}
		assert.Equal(t, wanted, got)
	})

	t.Run("No resource in state file", func(t *testing.T) {
		got, err := state.FromReader(strings.NewReader(`{
  "version": 4,
  "terraform_version": "1.1.9",
  "serial": 454,
  "lineage": "16",
  "outputs": {
    "datadog_synthetics_test_count": {
      "value": 387,
      "type": "number"
    }
  },
  "resources": []
}
`))
		require.NoError(t, err)
		wanted := state.TerraformState{Version: 4, Serial: 454, TerraformVersion: "1.1.9", Lineage: "16", Resources: []state.TerraformResource{}}
		assert.Equal(t, wanted, got)
	})

	t.Run("resource and outputs in state file", func(t *testing.T) {
		got, err := state.FromReader(strings.NewReader(`{
  "version": 4,
  "terraform_version": "1.1.9",
  "serial": 454,
  "lineage": "16",
  "outputs": {
    "datadog_synthetics_test_count": {
      "value": 387,
      "type": "number"
    }
  },
  "resources": [
    {
      "mode": "data",
      "type": "aws_caller_identity",
      "name": "current",
      "provider": "provider[\"registry.terraform.io/hashicorp/aws\"]",
      "instances": [
        {
          "schema_version": 0,
          "attributes": {
            "account_id": "123456789",
            "arn": "arn:aws:sts::123456789:assumed-role/test/instance",
            "id": "123456789",
            "user_id": "ABC:instance"
          },
          "sensitive_attributes": []
        }
      ]
    },
    {
      "module": "module.test",
      "mode": "managed",
      "type": "null_resource",
      "name": "dummy_trigger",
      "provider": "provider[\"registry.terraform.io/hashicorp/null\"]",
      "instances": [
        {
          "schema_version": 0,
          "attributes": {
            "id": "123"
          },
          "sensitive_attributes": [],
          "private": "AAA=="
        }
      ]
    }
  ]
}
`))
		require.NoError(t, err)
		wanted := state.TerraformState{
			Version:          4,
			Serial:           454,
			TerraformVersion: "1.1.9",
			Lineage:          "16",
			Resources: []state.TerraformResource{
				{
					Mode:     "data",
					Type:     "aws_caller_identity",
					Name:     "current",
					Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
					Instances: []state.TerraformResourceValue{
						{
							SchemaVersion: 0,
						},
					},
				},
				{
					Module:   "module.test",
					Mode:     "managed",
					Type:     "null_resource",
					Name:     "dummy_trigger",
					Provider: `provider["registry.terraform.io/hashicorp/null"]`,
					Instances: []state.TerraformResourceValue{
						{
							SchemaVersion: 0,
						},
					},
				},
			},
		}
		assert.Equal(t, wanted, got)
	})
}

func TestTerraformState_ListResources(t *testing.T) {
	t.Run("Should returns an empty resource list when empty state file is given", func(t *testing.T) {
		input := state.TerraformState{}
		expected := []state.TerraformResource{}

		assert.Equal(t, expected, input.ListResources(state.ResourceFilter{}))
	})
	t.Run("Should returns an empty resource list when no resources in state", func(t *testing.T) {
		input := state.TerraformState{
			Resources: []state.TerraformResource{},
		}
		expected := []state.TerraformResource{}

		assert.Equal(t, expected, input.ListResources(state.ResourceFilter{}))
	})
	t.Run("Should returns an empty resource list when no resources in state and filter is specified", func(t *testing.T) {
		input := state.TerraformState{
			Resources: []state.TerraformResource{},
		}
		filter := state.ResourceFilter{
			Type:     "null_resource",
			Module:   "module.test",
			Mode:     "managed",
			Name:     "dummy_trigger",
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}

		expected := []state.TerraformResource{}

		assert.Equal(t, expected, input.ListResources(filter))
	})
	t.Run("Should returns an empty resource list when non matching resources in state with specified filter", func(t *testing.T) {
		input := state.TerraformState{
			Version:          4,
			Serial:           454,
			TerraformVersion: "1.1.9",
			Lineage:          "16",
			Resources: []state.TerraformResource{
				{
					Mode:     "data",
					Type:     "aws_caller_identity",
					Name:     "current",
					Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
					Instances: []state.TerraformResourceValue{
						{
							SchemaVersion: 0,
						},
					},
				},
			},
		}
		filter := state.ResourceFilter{
			Type:     "null_resource",
			Module:   "module.test",
			Mode:     "managed",
			Name:     "dummy_trigger",
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}

		expected := []state.TerraformResource{}

		assert.Equal(t, expected, input.ListResources(filter))
	})
	t.Run("Should returns a non empty resource list when no filter", func(t *testing.T) {
		input := state.TerraformState{
			Version:          4,
			Serial:           454,
			TerraformVersion: "1.1.9",
			Lineage:          "16",
			Resources: []state.TerraformResource{
				{
					Mode:     "data",
					Type:     "aws_caller_identity",
					Name:     "current",
					Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
					Instances: []state.TerraformResourceValue{
						{
							SchemaVersion: 0,
						},
					},
				},
				{
					Module:   "module.test",
					Mode:     "managed",
					Type:     "null_resource",
					Name:     "dummy_trigger",
					Provider: `provider["registry.terraform.io/hashicorp/null"]`,
					Instances: []state.TerraformResourceValue{
						{
							SchemaVersion: 0,
						},
					},
				},
			},
		}
		filter := state.ResourceFilter{
			Type:     "null_resource",
			Module:   "module.test",
			Mode:     "managed",
			Name:     "dummy_trigger",
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}

		expected := []state.TerraformResource{
			{
				Module:   "module.test",
				Mode:     "managed",
				Type:     "null_resource",
				Name:     "dummy_trigger",
				Provider: `provider["registry.terraform.io/hashicorp/null"]`,
				Instances: []state.TerraformResourceValue{
					{
						SchemaVersion: 0,
					},
				},
			},
		}

		assert.Equal(t, expected, input.ListResources(filter))
	})
}

func TestFromReaderIndexKeys(t *testing.T) {
	got, err := state.FromReader(strings.NewReader(`{"version": 4, "resources": [{"mode": "managed", "type": "t", "name": "n", "instances": [{}, {"index_key": 0}, {"index_key": 12345678901}, {"index_key": "0"}, {"index_key": "a\\\"b"}]}]}`))
	require.NoError(t, err)
	require.Len(t, got.Resources, 1)
	assert.Equal(t, []string{"t.n", "t.n[0]", "t.n[12345678901]", `t.n["0"]`, `t.n["a\\\"b"]`}, got.Resources[0].InstanceAddresses())
}

func TestFromReaderErrors(t *testing.T) {
	resource := func(module, typ, name string) string {
		return `{"version": 4, "resources": [{"mode": "managed", "module": "` + module + `", "type": "` + typ + `", "name": "` + name + `"}]}`
	}
	tests := map[string]string{
		"empty file":                   "",
		"not JSON":                     "nope",
		"truncated":                    `{"version": 4, "resources": [`,
		"two documents":                `{"version": 4} {"version": 4}`,
		"trailing garbage":             `{"version": 4} }`,
		"no version":                   `{}`,
		"unsupported version":          `{"version": 3}`,
		"control character in version": `{"version": 4, "terraform_version": "1\u001b[2J"}`,
		"HCL in module":                resource(`module.a\n}\nlocals {`, "t", "n"),
		"HCL in type":                  resource("", `t {`, "n"),
		"HCL in name":                  resource("", "t", `n\n}`),
		"index in name":                resource("", "t", `n[0]`),
	}
	tests["object as index key"] = `{"version": 4, "resources": [{"mode": "managed", "type": "t", "name": "n", "instances": [{"index_key": {}}]}]}`
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := state.FromReader(strings.NewReader(input))
			require.Error(t, err)
		})
	}
}

func TestDeposedObjects(t *testing.T) {
	// An interrupted create_before_destroy leaves deposed objects next to the current one, with the same index key
	read := func(t *testing.T, instances string) state.TerraformResource {
		t.Helper()
		got, err := state.FromReader(strings.NewReader(`{"version": 4, "resources": [{"mode": "managed", "type": "t", "name": "n", "instances": ` + instances + `}]}`))
		require.NoError(t, err)
		require.Len(t, got.Resources, 1)
		return got.Resources[0]
	}

	t.Run("instances are listed once", func(t *testing.T) {
		resource := read(t, `[{"index_key": "a"}, {"index_key": "a", "deposed": "abcd1234"}, {"index_key": "b"}]`)
		assert.Equal(t, []string{`t.n["a"]`, `t.n["b"]`}, resource.InstanceAddresses())
	})

	t.Run("an instance with only a deposed object is listed", func(t *testing.T) {
		resource := read(t, `[{"deposed": "abcd1234"}]`)
		assert.Equal(t, []string{"t.n"}, resource.InstanceAddresses())
	})

	t.Run("a single instance can move to an indexed target", func(t *testing.T) {
		resource := read(t, `[{}, {"deposed": "abcd1234"}]`)
		got, err := state.GenerateMovedStatement(resource, `t.new["k"]`)
		require.NoError(t, err)
		assert.Equal(t, "moved {\n  from = t.n\n  to   = t.new[\"k\"]\n}\n", got)
	})

	t.Run("a keyed instance cannot move to an indexed target", func(t *testing.T) {
		resource := read(t, `[{"index_key": "a"}, {"index_key": "a", "deposed": "abcd1234"}]`)
		_, err := state.GenerateMovedStatement(resource, `t.new["k"]`)
		require.Error(t, err)
	})
}

func TestInstanceAddressesEscapeTemplates(t *testing.T) {
	tests := map[string]string{
		"${x}":  `t.n["$${x}"]`,
		"%{x}":  `t.n["%%{x}"]`,
		"$${x}": `t.n["$$${x}"]`,
		"$x %":  `t.n["$x %"]`,
	}
	for key, want := range tests {
		t.Run(key, func(t *testing.T) {
			resource := state.TerraformResource{Type: "t", Name: "n", Instances: []state.TerraformResourceValue{{IndexKey: key}}}
			assert.Equal(t, []string{want}, resource.InstanceAddresses())
		})
	}
}

func TestFromReaderEncryptedState(t *testing.T) {
	_, err := state.FromReader(strings.NewReader(`{"serial": 1, "lineage": "16", "meta": {"key_provider.pbkdf2.k": "e30="}, "encrypted_data": "AAAA", "encryption_version": "v0"}`))
	require.ErrorIs(t, err, state.ErrEncryptedState)
	assert.ErrorContains(t, err, "tofu state pull")
}

func FuzzFromReader(f *testing.F) {
	f.Add([]byte(`{"version": 4, "resources": [{"mode": "managed", "type": "t", "name": "n", "instances": [{"index_key": "k"}]}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := state.FromReader(bytes.NewReader(data))
		if err != nil {
			return
		}
		for _, resource := range got.Resources {
			for _, address := range resource.InstanceAddresses() {
				assert.False(t, strings.ContainsFunc(address, unicode.IsControl), "control character in %q", address)
			}
		}
	})
}
