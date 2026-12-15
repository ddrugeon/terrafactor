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

	"github.com/ddrugeon/terrafactor/internal/state"
	"github.com/spf13/cobra"
)

// NewRefactorCommand is the command to generate terraform moved directives
func NewRefactorCommand() *cobra.Command {
	var statePath string

	command := &cobra.Command{
		Use:   "refactor [flags] old_location new_location",
		Short: "Generate terraform moved directives",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return refactor(cmd, statePath, args[0], args[1])
		},
	}
	addStateFlag(command, &statePath)

	return command
}

func refactor(cmd *cobra.Command, statePath, oldLocation, newLocation string) error {
	terraformState, err := readState(statePath)
	if err != nil {
		return err
	}

	resource, err := terraformState.FindManagedResource(oldLocation)
	if err != nil {
		return fmt.Errorf("invalid old_location: %w", err)
	}

	statement, err := state.GenerateMovedStatement(resource, newLocation)
	if err != nil {
		return fmt.Errorf("invalid new_location: %w", err)
	}

	_, err = fmt.Fprint(cmd.OutOrStdout(), statement)
	return err
}
