package state_test

import (
	"testing"

	"github.com/ddrugeon/terrafactor/internal/state"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAddress(t *testing.T) {
	valid := map[string]state.Address{
		"type.name":                   {Type: "type", Name: "name"},
		"null_resource.my-name":       {Type: "null_resource", Name: "my-name"},
		"null_resource.été":           {Type: "null_resource", Name: "été"},
		"module.a.type.name":          {Module: "module.a", Type: "type", Name: "name"},
		"module.a[0].type.name":       {Module: "module.a[0]", Type: "type", Name: "name"},
		`module.a["x.y"].type.name`:   {Module: `module.a["x.y"]`, Type: "type", Name: "name"},
		`module.a["q\"]"].type.name`:  {Module: `module.a["q\"]"]`, Type: "type", Name: "name"},
		"module.a.module.b.type.name": {Module: "module.a.module.b", Type: "type", Name: "name"},
		"type.name[3]":                {Type: "type", Name: "name", Index: "[3]"},
		`module.a.type.name["k"]`:     {Module: "module.a", Type: "type", Name: "name", Index: `["k"]`},
	}
	for input, want := range valid {
		t.Run(input, func(t *testing.T) {
			got, err := state.ParseAddress(input)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}

	invalid := []string{
		"", " ", "type", ".", "type.", ".name", "type.name.", " type.name", "type.name\n",
		"module.name", "module.name.type", "module.name.type.", "module..type.name",
		"data.type.name", "resource.type.name", "type.1name",
		`type.name["a"b"]`, `type.name["a\"]`, "type.name[-1]", "type.name[]",
		"type.name[\"a\nb\"]", "type.name[\"\x1b\"]", "type.name[\"\\\x1b\"]",
		"type.name\n}\nlocals {", `module.a["k"]#.type.name`,
	}
	for _, input := range invalid {
		t.Run("invalid "+input, func(t *testing.T) {
			_, err := state.ParseAddress(input)
			require.ErrorIs(t, err, state.ErrInvalidAddress)
		})
	}
}
