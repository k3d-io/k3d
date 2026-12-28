/*
Copyright © 2020-2023 The k3d Author(s)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package cmd_test

import (
	"testing"

	"github.com/k3d-io/k3d/v5/cmd/cluster"
	"github.com/k3d-io/k3d/v5/cmd/node"
	"github.com/spf13/cobra"
)

func TestEditPortFlags(t *testing.T) {
	for name, newCmd := range map[string]func() *cobra.Command{
		"cluster": cluster.NewCmdClusterEdit,
		"node":    node.NewCmdNodeEdit,
	} {
		t.Run(name, func(t *testing.T) {
			for _, tc := range []struct {
				flags    []string
				conflict bool
			}{
				{[]string{"--port-add=8080:80", "--port-delete=9090:90"}, true},
				{[]string{"--port-delete=9090:90", "--port-add=8080:80"}, true},
				{[]string{"--port-add=8080:80", "--port-add=9090:90"}, false},
				{[]string{"--port-delete=8080:80", "--port-delete=9090:90"}, false},
			} {
				cmd := newCmd()
				if err := cmd.ParseFlags(tc.flags); err != nil {
					t.Fatal(err)
				}
				if err := cmd.ValidateFlagGroups(); (err != nil) != tc.conflict {
					t.Errorf("flags %v: expected conflict=%t, got %v", tc.flags, tc.conflict, err)
				}
			}
		})
	}
}
