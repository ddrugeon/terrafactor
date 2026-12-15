package resources_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ddrugeon/terrafactor/cmd/resources"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// realisticState mixes what real states contain: count and for_each indexes, the same
// resource name in several modules, a data source, and outputs that are not integers.
const realisticState = `{
  "version": 4,
  "terraform_version": "1.5.0",
  "serial": 1,
  "lineage": "16",
  "outputs": {
    "text": {"value": "hello", "type": "string"},
    "pair": {"value": [1, "a"], "type": ["tuple", ["number", "string"]]}
  },
  "resources": [
    {"mode": "data", "type": "null_resource", "name": "lookup", "provider": "p", "instances": [{"attributes": {}}]},
    {"mode": "data", "type": "null_resource", "name": "single", "provider": "p", "instances": [{"attributes": {}}]},
    {"mode": "managed", "type": "null_resource", "name": "single", "provider": "p", "instances": [{"attributes": {"id": "1"}}]},
    {"module": "module.a", "mode": "managed", "type": "null_resource", "name": "single", "provider": "p", "instances": [{"attributes": {}}]},
    {"module": "module.a.module.b[\"k.1\"]", "mode": "managed", "type": "null_resource", "name": "nested", "provider": "p", "instances": [{"attributes": {}}]},
    {"mode": "managed", "type": "null_resource", "name": "counted", "provider": "p", "instances": [{"index_key": 0}, {"index_key": 1}]},
    {"mode": "managed", "type": "null_resource", "name": "keyed", "provider": "p", "instances": [{"index_key": "a\"b"}, {"index_key": "\u001b[2J"}]}
  ]
}`

func writeState(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func execute(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	command := resources.NewResourceCommand()
	command.SetOut(&out)
	command.SetErr(&errOut)
	command.SetArgs(args)
	err = command.Execute()
	return out.String(), errOut.String(), err
}

func TestRefactor(t *testing.T) {
	path := writeState(t, realisticState)

	tests := map[string]struct {
		from, to, want string
	}{
		"root address ignores modules and data sources": {
			from: "null_resource.single", to: "null_resource.new",
			want: "moved {\n  from = null_resource.single\n  to   = null_resource.new\n}\n",
		},
		"module address": {
			from: "module.a.null_resource.single", to: "null_resource.new",
			want: "moved {\n  from = module.a.null_resource.single\n  to   = null_resource.new\n}\n",
		},
		"nested and indexed module address": {
			from: `module.a.module.b["k.1"].null_resource.nested`, to: "null_resource.new",
			want: "moved {\n  from = module.a.module.b[\"k.1\"].null_resource.nested\n  to   = null_resource.new\n}\n",
		},
		"count resource gives one block": {
			from: "null_resource.counted", to: "null_resource.new",
			want: "moved {\n  from = null_resource.counted\n  to   = null_resource.new\n}\n",
		},
		"for_each resource gives one block": {
			from: "null_resource.keyed", to: "null_resource.new",
			want: "moved {\n  from = null_resource.keyed\n  to   = null_resource.new\n}\n",
		},
		"single instance to an indexed target": {
			from: "null_resource.single", to: `null_resource.new["a"]`,
			want: "moved {\n  from = null_resource.single\n  to   = null_resource.new[\"a\"]\n}\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			stdout, stderr, err := execute(t, "refactor", "-t", path, tt.from, tt.to)
			require.NoError(t, err)
			assert.Equal(t, tt.want, stdout)
			assert.Empty(t, stderr)
		})
	}
}

func TestRefactorErrors(t *testing.T) {
	const from, to = "null_resource.single", "null_resource.new"

	tests := map[string]struct {
		state, from, to string
	}{
		"not JSON":                     {state: "nope", from: from, to: to},
		"truncated JSON":               {state: `{"version": 4, "resources": [`, from: from, to: to},
		"empty file":                   {state: "", from: from, to: to},
		"nothing matches":              {state: realisticState, from: "null_resource.typo", to: to},
		"data source only":             {state: realisticState, from: "null_resource.lookup", to: to},
		"data source address":          {state: realisticState, from: "data.null_resource.single", to: to},
		"empty old location":           {state: realisticState, from: "", to: to},
		"indexed old location":         {state: realisticState, from: "null_resource.counted[0]", to: to},
		"invalid new location":         {state: realisticState, from: from, to: "not a valid address !!"},
		"several instances to one key": {state: realisticState, from: "null_resource.counted", to: `null_resource.new["a"]`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			stdout, stderr, err := execute(t, "refactor", "-t", writeState(t, tt.state), tt.from, tt.to)
			require.Error(t, err)
			assert.Empty(t, stdout, "stdout is redirected to .tf files, so it must stay clean")
			assert.Contains(t, stderr, err.Error())
		})
	}

	t.Run("missing file", func(t *testing.T) {
		stdout, _, err := execute(t, "refactor", "-t", filepath.Join(t.TempDir(), "missing.json"), from, to)
		require.ErrorIs(t, err, os.ErrNotExist)
		assert.Empty(t, stdout)
	})
}

func TestList(t *testing.T) {
	path := writeState(t, realisticState)

	t.Run("shows each managed instance with its index", func(t *testing.T) {
		stdout, _, err := execute(t, "list", "-t", path)
		require.NoError(t, err)
		for _, want := range []string{
			"1.5.0",
			"module.a.null_resource.single",
			`module.a.module.b["k.1"].null_resource.nested`,
			"null_resource.counted[0]",
			"null_resource.counted[1]",
			`null_resource.keyed["a\"b"]`,
		} {
			assert.Contains(t, stdout, want)
		}
	})

	t.Run("does not send control characters from the state to the terminal", func(t *testing.T) {
		stdout, _, err := execute(t, "list", "-t", path)
		require.NoError(t, err)
		assert.NotContains(t, stdout, "\x1b[2J")
		assert.Contains(t, stdout, `null_resource.keyed["\x1b[2J"]`)
	})

	t.Run("applies the filter in every module", func(t *testing.T) {
		stdout, _, err := execute(t, "list", "-t", path, "-f", "null_resource.single")
		require.NoError(t, err)
		assert.Contains(t, stdout, "module.a.null_resource.single")
		assert.NotContains(t, stdout, "counted")
	})

	t.Run("hides data sources", func(t *testing.T) {
		stdout, _, err := execute(t, "list", "-t", path)
		require.NoError(t, err)
		assert.NotContains(t, stdout, "lookup")
	})

	t.Run("rejects an invalid filter", func(t *testing.T) {
		_, _, err := execute(t, "list", "-t", path, "-f", "resource.null_resource.single")
		require.Error(t, err)
	})

	t.Run("rejects an unreadable state", func(t *testing.T) {
		stdout, _, err := execute(t, "list", "-t", writeState(t, "nope"))
		require.Error(t, err)
		assert.Empty(t, stdout)
	})
}
