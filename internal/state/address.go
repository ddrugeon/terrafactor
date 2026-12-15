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
	"fmt"
	"regexp"
)

// ErrInvalidAddress is returned when a string is not a supported resource address
var ErrInvalidAddress = errors.New("address must conform to pattern: type.name or module.module_name.type.name")

// Control characters are refused everywhere, so a valid address is safe to print.
const (
	identifierPattern = `[\p{L}_][\p{L}\p{N}_-]*`
	indexPattern      = `\[(?:[0-9]+|"(?:[^"\\\p{Cc}]|\\[^\p{Cc}])*")\]`
	modulePattern     = `module\.` + identifierPattern + `(?:` + indexPattern + `)?`
)

var addressRegexp = regexp.MustCompile(
	`^(?:(` + modulePattern + `(?:\.` + modulePattern + `)*)\.)?(` + identifierPattern + `)\.(` + identifierPattern + `)(` + indexPattern + `)?$`,
)

// Address is the location of a managed resource in a terraform configuration
type Address struct {
	// Module is the full module path, such as module.a["key"].module.b. It is empty for the root module.
	Module string
	Type   string
	Name   string
	// Index is the instance index with its brackets, such as [0] or ["key"]
	Index string
}

// ParseAddress reads an address such as module.a["key"].type.name[0]
func ParseAddress(value string) (Address, error) {
	fields := addressRegexp.FindStringSubmatch(value)
	if fields == nil || fields[2] == "module" {
		return Address{}, fmt.Errorf("%w: %q", ErrInvalidAddress, value)
	}

	return Address{Module: fields[1], Type: fields[2], Name: fields[3], Index: fields[4]}, nil
}
