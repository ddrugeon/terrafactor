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
	"errors"
	"strings"
)

// ResourceFilter is a struct giving criteria to filter resources
type ResourceFilter struct {
	Type     string
	Mode     string
	Name     string
	Provider string
	Module   string
}

// Matches return true if all ResourceFilter properties matches specified resource.
// An empty property matches everything.
func (f ResourceFilter) Matches(resource TerraformResource) bool {
	return matches(f.Type, resource.Type) &&
		matches(f.Mode, resource.Mode) &&
		matches(f.Module, resource.Module) &&
		matches(f.Provider, resource.Provider) &&
		matches(f.Name, resource.Name)
}

func matches(criterion, value string) bool {
	return criterion == "" || criterion == value
}

// CreateResourceFilterFromString create a ResourceFilter from a string. A blank string gives
// a filter matching every resource.
func CreateResourceFilterFromString(filter string) (*ResourceFilter, error) {
	if strings.TrimSpace(filter) == "" {
		return &ResourceFilter{}, nil
	}

	address, err := ParseAddress(filter)
	if err != nil {
		return nil, err
	}
	if address.Index != "" {
		return nil, errors.New("filter cannot have an instance index")
	}

	return &ResourceFilter{Module: address.Module, Type: address.Type, Name: address.Name}, nil
}
