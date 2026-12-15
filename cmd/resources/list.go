// Package resources create cli commands to manage ressources found in terraform state file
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

	"github.com/ddrugeon/terrafactor/cmd/options"
	"github.com/ddrugeon/terrafactor/internal/state"
	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
	"github.com/spf13/cobra"
)

// NewListCommand creates a new `resources list` command
func NewListCommand() *cobra.Command {
	var statePath, filter string

	command := &cobra.Command{
		Use:   "list",
		Short: "List resources found in given tfstate",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			return listResources(cmd, statePath, filter)
		},
	}
	addStateFlag(command, &statePath)
	arg := options.Args[options.ArgResourceFilter]
	command.Flags().StringVarP(&filter, options.ArgResourceFilter, arg.Short, arg.DefaultValue, arg.Description)

	return command
}

func listResources(cmd *cobra.Command, statePath, filterString string) error {
	filter, err := state.CreateResourceFilterFromString(filterString)
	if err != nil {
		return fmt.Errorf("invalid filter: %w", err)
	}
	filter.Mode = state.ManagedMode

	terraformState, err := readState(statePath)
	if err != nil {
		return err
	}

	header, err := pterm.DefaultPanel.WithPanels(pterm.Panels{
		{{Data: pterm.Yellow("\nTerraform Version:\nProcessed State file:")}, {Data: fmt.Sprintf("\n%s\n%s", terraformState.TerraformVersion, statePath)}},
	}).WithPadding(5).Srender()
	if err != nil {
		return err
	}

	items := pterm.LeveledList{{Level: 0, Text: pterm.Yellow("Resources")}}
	for _, resource := range terraformState.ListResources(*filter) {
		for _, address := range resource.InstanceAddresses() {
			items = append(items, pterm.LeveledListItem{Level: 1, Text: address})
		}
	}
	tree, err := pterm.DefaultTree.WithRoot(putils.TreeFromLeveledList(items)).Srender()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\n%s\n", header, tree)
	return err
}
