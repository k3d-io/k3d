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

package config

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	conf "github.com/k3d-io/k3d/v5/pkg/config/v1alpha5"
	"github.com/k3d-io/k3d/v5/pkg/runtimes"
	k3d "github.com/k3d-io/k3d/v5/pkg/types"
	"github.com/k3d-io/k3d/v5/pkg/types/k3s"
	"github.com/spf13/viper"
	"gotest.tools/assert"
)

func TestProcessClusterConfig(t *testing.T) {
	cfgFile := "./test_assets/config_test_simple.yaml"

	vip := viper.New()
	vip.SetConfigFile(cfgFile)
	_ = vip.ReadInConfig()

	cfg, err := FromViper(vip)
	if err != nil {
		t.Error(err)
	}

	t.Logf("\n========== Read Config and transform to cluster ==========\n%+v\n=================================\n", cfg)

	clusterCfg, err := TransformSimpleToClusterConfig(context.Background(), runtimes.Docker, cfg.(conf.SimpleConfig), cfgFile)
	if err != nil {
		t.Error(err)
	}

	// append some volume to test K3s volume shortcut expansion
	clusterCfg.Cluster.Nodes[0].Volumes = append(clusterCfg.Cluster.Nodes[0].Volumes, "/tmp/testexpansion:k3s-storage:rw")

	t.Logf("\n========== Process Cluster Config (non-host network) ==========\n%+v\n=================================\n", cfg)

	clusterCfg, err = ProcessClusterConfig(*clusterCfg)
	require.NoError(t, err)
	assert.Assert(t, clusterCfg.ClusterCreateOpts.DisableLoadBalancer == false, "The load balancer should be enabled")

	for _, v := range clusterCfg.Cluster.Nodes[0].Volumes {
		if strings.HasPrefix(v, "/tmp/testexpansion") {
			assert.Assert(t, strings.Contains(v, k3s.K3sPathStorage), "volume path shortcut expansion of k3s-storage didn't work")
		}
	}

	t.Logf("\n===== Resulting Cluster Config (non-host network) =====\n%+v\n===============\n", clusterCfg)

	t.Logf("\n========== Process Cluster Config (host network) ==========\n%+v\n=================================\n", cfg)

	clusterCfg.Cluster.Network.Name = "host"
	clusterCfg, err = ProcessClusterConfig(*clusterCfg)
	require.NoError(t, err)
	assert.Assert(t, clusterCfg.ClusterCreateOpts.DisableLoadBalancer == true, "The load balancer should be disabled")

	t.Logf("\n===== Resulting Cluster Config (host network) =====\n%+v\n===============\n", clusterCfg)
	t.Logf("\n===== First Node in Resulting Cluster Config (host network) =====\n%+v\n===============\n", clusterCfg.Cluster.Nodes[0])
}

func TestProcessClusterConfigVolumeShortcuts(t *testing.T) {
	tests := map[string]struct {
		volume   string
		expected string
	}{
		"plain source": {
			volume:   "/tmp/data:k3s-storage",
			expected: "/tmp/data:" + k3s.K3sPathStorage,
		},
		"source path contains the shortcut name": {
			volume:   "/home/me/k3s-manifests:k3s-manifests",
			expected: "/home/me/k3s-manifests:" + k3s.K3sPathManifests,
		},
		"named volume equals the shortcut name": {
			volume:   "k3s-storage:k3s-storage",
			expected: "k3s-storage:" + k3s.K3sPathStorage,
		},
		"with options": {
			volume:   "k3d-k3s-storage:k3s-storage:rw",
			expected: "k3d-k3s-storage:" + k3s.K3sPathStorage + ":rw",
		},
		"destination only": {
			volume:   "k3s-storage",
			expected: k3s.K3sPathStorage,
		},
		"no shortcut": {
			volume:   "/home/me/k3s-storage:/data",
			expected: "/home/me/k3s-storage:/data",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if runtime.GOOS == "windows" && strings.Count(tt.volume, ":") > 1 {
				t.Skip("on Windows, the first of three parts is taken as a drive letter")
			}
			clusterCfg, err := ProcessClusterConfig(conf.ClusterConfig{
				Cluster: k3d.Cluster{
					Nodes: []*k3d.Node{{Name: "test", Volumes: []string{tt.volume}}},
				},
			})
			require.NoError(t, err)
			require.Equal(t, []string{tt.expected}, clusterCfg.Cluster.Nodes[0].Volumes)
		})
	}
}
