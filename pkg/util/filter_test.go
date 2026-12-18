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

package util

import (
	"testing"

	k3d "github.com/k3d-io/k3d/v5/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterNodes_LoadBalancerWithOtherFilters(t *testing.T) {
	server0 := &k3d.Node{Name: "k3d-test-server-0", Role: k3d.ServerRole}
	agent0 := &k3d.Node{Name: "k3d-test-agent-0", Role: k3d.AgentRole}
	lb := &k3d.Node{Name: "k3d-test-serverlb", Role: k3d.LoadBalancerRole}
	nodes := []*k3d.Node{server0, agent0, lb}

	t.Run("loadbalancer followed by server", func(t *testing.T) {
		got, err := FilterNodes(nodes, []string{"loadbalancer", "server:0"})
		require.NoError(t, err)
		assert.Equal(t, []*k3d.Node{lb, server0}, got)
	})

	t.Run("server, loadbalancer, and agent", func(t *testing.T) {
		got, err := FilterNodes(nodes, []string{"server:0", "loadbalancer", "agent:0"})
		require.NoError(t, err)
		assert.Equal(t, []*k3d.Node{server0, lb, agent0}, got)
	})

	t.Run("duplicate loadbalancer is deduplicated", func(t *testing.T) {
		got, err := FilterNodes(nodes, []string{"loadbalancer", "loadbalancer"})
		require.NoError(t, err)
		assert.Equal(t, []*k3d.Node{lb}, got)
	})

	t.Run("missing loadbalancer returns error", func(t *testing.T) {
		_, err := FilterNodes([]*k3d.Node{server0, agent0}, []string{"loadbalancer", "server:0"})
		require.Error(t, err)
	})
}
