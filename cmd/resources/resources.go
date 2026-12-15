// Package resources list cli commands to list all ressources and modules found in terraform state file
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
package resources

import (
	"fmt"
	"os"

	"github.com/ddrugeon/terrafactor/cmd/options"
	"github.com/ddrugeon/terrafactor/internal/state"
	"github.com/spf13/cobra"
)

// NewResourceCommand creates a new `resources`command
func NewResourceCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "resources",
		Short: "Command related to terraform resources.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	command.AddCommand(NewListCommand())
	command.AddCommand(NewRefactorCommand())
	return command
}

// addStateFlag adds the required flag giving the path of the state file
func addStateFlag(command *cobra.Command, path *string) {
	arg := options.Args[options.ArgTFStateFile]
	command.Flags().StringVarP(path, options.ArgTFStateFile, arg.Short, arg.DefaultValue, arg.Description)
	if err := command.MarkFlagRequired(options.ArgTFStateFile); err != nil {
		panic(err) // only possible if the flag above is not defined
	}
}

func readState(path string) (state.TerraformState, error) {
	file, err := os.Open(path)
	if err != nil {
		return state.TerraformState{}, fmt.Errorf("cannot open terraform state file: %w", err)
	}
	defer func() { _ = file.Close() }()

	terraformState, err := state.FromReader(file)
	if err != nil {
		return state.TerraformState{}, fmt.Errorf("cannot read %s: %w", path, err)
	}

	return terraformState, nil
}
