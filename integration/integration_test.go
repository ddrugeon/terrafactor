// Package integration_test checks terrafactor against real Terraform and OpenTofu binaries.
//
// It is a separate module, so that the dependencies of testcontainers stay out of the CLI.
// The tests need a running Docker daemon. They only use the built-in terraform_data resource:
// once the images are pulled, nothing is downloaded.
package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
)

const (
	terraformImage = "hashicorp/terraform:1.17.3"
	tofuImage      = "ghcr.io/opentofu/opentofu:1.13.11"
)

// appModule is available as ./app in every workspace
const appModule = `resource "terraform_data" "inside" {}`

var terrafactorPath string

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	dir, err := os.MkdirTemp("", "terrafactor")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	terrafactorPath = filepath.Join(dir, "terrafactor")
	if runtime.GOOS == "windows" {
		terrafactorPath += ".exe"
	}
	build := exec.Command("go", "build", "-o", terrafactorPath, ".")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "cannot build terrafactor: %v\n%s", err, output)
		return 1
	}

	return m.Run()
}

// tool is a running container with the terraform or tofu binary
type tool struct {
	binary    string
	container testcontainers.Container
}

func startTool(t *testing.T, image, binary string) tool {
	t.Helper()
	container, err := testcontainers.Run(t.Context(), image,
		testcontainers.WithEntrypoint("tail", "-f", "/dev/null"),
		testcontainers.WithEnv(map[string]string{"CHECKPOINT_DISABLE": "1"}),
	)
	testcontainers.CleanupContainer(t, container, testcontainers.StopTimeout(0))
	require.NoError(t, err)

	return tool{binary: binary, container: container}
}

// forEachTool runs the test in parallel with Terraform and OpenTofu
func forEachTool(t *testing.T, test func(t *testing.T, tool tool)) {
	t.Helper()
	for binary, image := range map[string]string{"terraform": terraformImage, "tofu": tofuImage} {
		t.Run(binary, func(t *testing.T) {
			t.Parallel()
			test(t, startTool(t, image, binary))
		})
	}
}

// workspace is a directory of the container with its own configuration and local state
type workspace struct {
	tool
	dir string
}

var unsafePathCharacters = regexp.MustCompile(`[^A-Za-z0-9]+`)

func (tl tool) newWorkspace(t *testing.T, config string) workspace {
	t.Helper()
	ws := workspace{tool: tl, dir: "/work/" + unsafePathCharacters.ReplaceAllString(t.Name(), "_")}
	ws.write(t, "app/main.tf", appModule)
	ws.write(t, "main.tf", config)
	return ws
}

func (ws workspace) write(t *testing.T, name, content string) {
	t.Helper()
	require.NoError(t, ws.container.CopyToContainer(t.Context(), []byte(content), path.Join(ws.dir, name), 0o644))
}

func (ws workspace) read(t *testing.T, name string) []byte {
	t.Helper()
	reader, err := ws.container.CopyFileFromContainer(t.Context(), path.Join(ws.dir, name))
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	return content
}

// exec runs a tool command, with an optional shell redirection, and returns its exit code and output
func (ws workspace) exec(t *testing.T, command string) (int, string) {
	t.Helper()
	code, reader, err := ws.container.Exec(t.Context(), []string{"sh", "-c", ws.binary + " " + command},
		tcexec.WithWorkingDir(ws.dir), tcexec.Multiplexed())
	require.NoError(t, err)
	output, err := io.ReadAll(reader)
	require.NoError(t, err)
	return code, string(output)
}

func (ws workspace) run(t *testing.T, command string) string {
	t.Helper()
	code, output := ws.exec(t, command)
	require.Zero(t, code, "%s %s\n%s", ws.binary, command, output)
	return output
}

func (ws workspace) apply(t *testing.T) {
	t.Helper()
	ws.run(t, "init -no-color -input=false")
	ws.run(t, "apply -no-color -input=false -auto-approve")
}

// pullState writes the output of `state pull` to a local file and returns its path
func (ws workspace) pullState(t *testing.T) string {
	t.Helper()
	ws.run(t, "state pull > pulled.json")
	return ws.download(t, "pulled.json")
}

func (ws workspace) download(t *testing.T, name string) string {
	t.Helper()
	local := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(local, ws.read(t, name), 0o600))
	return local
}

type resourceChange struct {
	Address         string `json:"address"`
	PreviousAddress string `json:"previous_address"`
	Deposed         string `json:"deposed"`
	Change          struct {
		Actions []string `json:"actions"`
	} `json:"change"`
}

// planMoves plans the configuration and returns the moves, from previous to new address.
// Any other change than the removal of a deposed object fails the test.
func (ws workspace) planMoves(t *testing.T) map[string]string {
	t.Helper()
	ws.run(t, "init -no-color -input=false")
	ws.run(t, "plan -no-color -input=false -out=tfplan")
	ws.run(t, "show -json tfplan > plan.json")

	var plan struct {
		ResourceChanges []resourceChange `json:"resource_changes"`
	}
	require.NoError(t, json.Unmarshal(ws.read(t, "plan.json"), &plan))

	moves := map[string]string{}
	for _, change := range plan.ResourceChanges {
		if change.Deposed != "" {
			continue
		}
		assert.Equal(t, []string{"no-op"}, change.Change.Actions, change.Address)
		if change.PreviousAddress != "" {
			moves[change.PreviousAddress] = change.Address
		}
	}
	return moves
}

func terrafactor(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	command := exec.CommandContext(t.Context(), terrafactorPath, args...)
	command.Stdout, command.Stderr = &out, &errOut
	err = command.Run()
	return out.String(), errOut.String(), err
}

func refactor(t *testing.T, statePath, from, to string) string {
	t.Helper()
	stdout, stderr, err := terrafactor(t, "resources", "refactor", "-t", statePath, from, to)
	require.NoError(t, err, stderr)
	return stdout
}

var (
	ansiSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	treeItem     = regexp.MustCompile(`(?m)^ +[├└]──\S* *(.+?) *$`)
)

// list returns the addresses printed by `resources list`
func list(t *testing.T, statePath string) []string {
	t.Helper()
	stdout, stderr, err := terrafactor(t, "resources", "list", "-t", statePath)
	require.NoError(t, err, stderr)

	addresses := []string{}
	for _, match := range treeItem.FindAllStringSubmatch(ansiSequence.ReplaceAllString(stdout, ""), -1) {
		addresses = append(addresses, match[1])
	}
	return addresses
}

func TestRefactor(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		before, after string
		from, to      string
		want          map[string]string
	}{
		"rename": {
			before: `resource "terraform_data" "old" {}`,
			after:  `resource "terraform_data" "new" {}`,
			from:   "terraform_data.old", to: "terraform_data.new",
			want: map[string]string{"terraform_data.old": "terraform_data.new"},
		},
		"count": {
			before: `resource "terraform_data" "old" { count = 2 }`,
			after:  `resource "terraform_data" "new" { count = 2 }`,
			from:   "terraform_data.old", to: "terraform_data.new",
			want: map[string]string{
				"terraform_data.old[0]": "terraform_data.new[0]",
				"terraform_data.old[1]": "terraform_data.new[1]",
			},
		},
		"for_each with special keys": {
			before: `resource "terraform_data" "old" { for_each = toset(["a\"b", "c.d", "$${x}", "é"]) }`,
			after:  `resource "terraform_data" "new" { for_each = toset(["a\"b", "c.d", "$${x}", "é"]) }`,
			from:   "terraform_data.old", to: "terraform_data.new",
			want: map[string]string{
				`terraform_data.old["a\"b"]`:  `terraform_data.new["a\"b"]`,
				`terraform_data.old["c.d"]`:   `terraform_data.new["c.d"]`,
				`terraform_data.old["$${x}"]`: `terraform_data.new["$${x}"]`,
				`terraform_data.old["é"]`:     `terraform_data.new["é"]`,
			},
		},
		"single instance to a key": {
			before: `resource "terraform_data" "old" {}`,
			after:  `resource "terraform_data" "new" { for_each = toset(["k"]) }`,
			from:   "terraform_data.old", to: `terraform_data.new["k"]`,
			want: map[string]string{"terraform_data.old": `terraform_data.new["k"]`},
		},
		"into a module": {
			before: `resource "terraform_data" "old" {}`,
			after: `module "app" {
  source   = "./app"
  for_each = toset(["k.1"])
}`,
			from: "terraform_data.old", to: `module.app["k.1"].terraform_data.inside`,
			want: map[string]string{"terraform_data.old": `module.app["k.1"].terraform_data.inside`},
		},
		"out of a module": {
			before: `module "app" {
  source   = "./app"
  for_each = toset(["$${y}"])
}`,
			after: `resource "terraform_data" "new" {}`,
			from:  `module.app["$${y}"].terraform_data.inside`, to: "terraform_data.new",
			want: map[string]string{`module.app["$${y}"].terraform_data.inside`: "terraform_data.new"},
		},
	}

	forEachTool(t, func(t *testing.T, tool tool) {
		t.Helper()
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				ws := tool.newWorkspace(t, tt.before)
				ws.apply(t)

				moved := refactor(t, ws.pullState(t), tt.from, tt.to)
				ws.write(t, "main.tf", tt.after)
				ws.write(t, "moved.tf", moved)

				assert.Equal(t, tt.want, ws.planMoves(t))
			})
		}
	})
}

func TestListMatchesStateList(t *testing.T) {
	t.Parallel()
	forEachTool(t, func(t *testing.T, tool tool) {
		t.Helper()
		ws := tool.newWorkspace(t, `
resource "terraform_data" "single" {}
resource "terraform_data" "counted" { count = 2 }
resource "terraform_data" "keyed" { for_each = toset(["a\"b", "c.d", "$${x}", "%%{x}", "é"]) }
module "app" {
  source   = "./app"
  for_each = toset(["k.1", "$${y}"])
}
output "pair" { value = [1, "a"] }
`)
		ws.apply(t)

		want := strings.Split(strings.TrimSpace(ws.run(t, "state list")), "\n")
		require.Len(t, want, 10)
		assert.ElementsMatch(t, want, list(t, ws.pullState(t)))
	})
}

// The replacement is created, then the failing dependent stops the apply before the replaced object
// is destroyed: it stays in the state, as deposed
func TestDeposedObject(t *testing.T) {
	t.Parallel()
	const before = `
resource "terraform_data" "old" {
  triggers_replace = 1
  lifecycle { create_before_destroy = true }
}
`
	const interrupted = `
resource "terraform_data" "old" {
  triggers_replace = 2
  lifecycle { create_before_destroy = true }
}
resource "terraform_data" "dependent" {
  lifecycle {
    precondition {
      condition     = terraform_data.old.id == "unknown until apply"
      error_message = "stop here"
    }
  }
}
`

	forEachTool(t, func(t *testing.T, tool tool) {
		t.Helper()
		ws := tool.newWorkspace(t, before)
		ws.apply(t)
		ws.write(t, "main.tf", interrupted)
		code, output := ws.exec(t, "apply -no-color -input=false -auto-approve")
		require.NotZero(t, code, output)

		statePath := ws.pullState(t)
		content, err := os.ReadFile(statePath)
		require.NoError(t, err)
		require.Contains(t, string(content), `"deposed"`)

		assert.Equal(t, []string{"terraform_data.old"}, list(t, statePath))

		moved := refactor(t, statePath, "terraform_data.old", `terraform_data.new["k"]`)
		ws.write(t, "moved.tf", moved)
		ws.write(t, "main.tf", `
resource "terraform_data" "new" {
  for_each         = toset(["k"])
  triggers_replace = 2
}
`)
		assert.Equal(t, map[string]string{"terraform_data.old": `terraform_data.new["k"]`}, ws.planMoves(t))
	})
}

// State encryption and the enabled argument only exist in OpenTofu
func TestOpenTofuEncryptedState(t *testing.T) {
	t.Parallel()
	config := func(name string) string {
		return fmt.Sprintf(`
terraform {
  encryption {
    key_provider "pbkdf2" "test" { passphrase = "not-a-secret-only-for-tests" }
    method "aes_gcm" "test" { keys = key_provider.pbkdf2.test }
    state { method = method.aes_gcm.test }
  }
}
resource "terraform_data" %q {
  lifecycle { enabled = true }
}
`, name)
	}

	ws := startTool(t, tofuImage, "tofu").newWorkspace(t, config("old"))
	ws.apply(t)

	stdout, stderr, err := terrafactor(t, "resources", "list", "-t", ws.download(t, "terraform.tfstate"))
	require.Error(t, err)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "tofu state pull")

	moved := refactor(t, ws.pullState(t), "terraform_data.old", "terraform_data.new")
	ws.write(t, "main.tf", config("new"))
	ws.write(t, "moved.tf", moved)
	assert.Equal(t, map[string]string{"terraform_data.old": "terraform_data.new"}, ws.planMoves(t))
}
