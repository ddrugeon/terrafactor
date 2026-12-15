package state_test

import (
	"testing"

	"github.com/ddrugeon/terrafactor/internal/state"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThatFilterMatchReturnsTrueWhenResourceMatches(t *testing.T) {
	resource := state.TerraformResource{
		Type:     "null_resource",
		Module:   "module.test",
		Mode:     "managed",
		Name:     "dummy_trigger",
		Provider: `provider["registry.terraform.io/hashicorp/null"]`,
	}

	t.Run("Return True if Type matches", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type: "null_resource",
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Return True if Mode matches", func(t *testing.T) {
		filter := state.ResourceFilter{
			Mode: "managed",
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Return True if Module matches", func(t *testing.T) {
		filter := state.ResourceFilter{
			Module: "module.test",
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Return True if Name matches", func(t *testing.T) {
		filter := state.ResourceFilter{
			Name: "dummy_trigger",
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Return True if Provider matches", func(t *testing.T) {
		filter := state.ResourceFilter{
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Filter on all resource properties", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type:     "null_resource",
			Module:   "module.test",
			Mode:     "managed",
			Name:     "dummy_trigger",
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}
		assert.True(t, filter.Matches(resource))
	})

	t.Run("Should returns true if filter criteria are empty", func(t *testing.T) {
		filter := state.ResourceFilter{}
		assert.True(t, filter.Matches(resource))
	})
}

func TestThatFilterMatchReturnsFalseWhenResourceNotMatches(t *testing.T) {
	resource := state.TerraformResource{
		Type:     "aws_caller_identity",
		Module:   "",
		Mode:     "data",
		Name:     "dummy_trigger",
		Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
	}

	t.Run("Filter only on resource type", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type: "null_resource",
		}
		assert.False(t, filter.Matches(resource))
	})
	t.Run("Filter only on resource module name", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type:   "aws_caller_identity",
			Module: "module",
		}
		assert.False(t, filter.Matches(resource))
	})
	t.Run("Filter only on resource mode", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type:   "aws_caller_identity",
			Module: "",
			Mode:   "managed",
		}
		assert.False(t, filter.Matches(resource))
	})
	t.Run("Filter only on resource name", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type:     "aws_caller_identity",
			Module:   "",
			Mode:     "data",
			Name:     "toto",
			Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
		}
		assert.False(t, filter.Matches(resource))
	})
	t.Run("Filter only on resource provider name", func(t *testing.T) {
		filter := state.ResourceFilter{
			Type:     "aws_caller_identity",
			Module:   "",
			Mode:     "data",
			Name:     "dummy_trigger",
			Provider: `provider["registry.terraform.io/hashicorp/null"]`,
		}
		assert.False(t, filter.Matches(resource))
	})
}

func TestCreateResourceFilterFromString(t *testing.T) {
	valid := map[string]state.ResourceFilter{
		"":          {},
		"  ":        {},
		"type.name": {Type: "type", Name: "name"},
		"module.module_name.type.name": {
			Module: "module.module_name",
			Type:   "type",
			Name:   "name",
		},
	}
	for input, expected := range valid {
		t.Run("valid "+input, func(t *testing.T) {
			output, err := state.CreateResourceFilterFromString(input)
			require.NoError(t, err)
			require.NotNil(t, output)
			assert.Equal(t, expected, *output)
		})
	}

	invalid := []string{
		"type",
		".",
		"type.",
		".name",
		"type.name.",
		"type.name[0]",
		"module.name.",
		"module.name.type",
		"module.name.type.",
		"module.name.type..",
	}
	for _, input := range invalid {
		t.Run("invalid "+input, func(t *testing.T) {
			output, err := state.CreateResourceFilterFromString(input)
			require.Error(t, err)
			assert.Nil(t, output)
		})
	}
}
