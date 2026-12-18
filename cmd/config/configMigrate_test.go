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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestConfigMigratePreservesKubeconfigOptions(t *testing.T) {
	const inputHeader = "apiVersion: k3d.io/%s\nkind: Simple\nservers: 2\noptions:\n  k3d:\n    wait: true\n"
	const kubeconfigHeader = "  kubeconfig:\n"
	tests := []struct {
		name    string
		version string
		options string
		want    map[string]bool
	}{
		{
			name:    "both explicitly false",
			version: "v1alpha5",
			options: kubeconfigHeader + "    updateDefaultKubeconfig: false\n    switchCurrentContext: false\n",
			want:    map[string]bool{"updateDefaultKubeconfig": false, "switchCurrentContext": false},
		},
		{
			name:    "migrate false and true from v1alpha4",
			version: "v1alpha4",
			options: kubeconfigHeader + "    updateDefaultKubeconfig: true\n    switchCurrentContext: false\n",
			want:    map[string]bool{"updateDefaultKubeconfig": true, "switchCurrentContext": false},
		},
		{
			name:    "migrate false and omitted from v1alpha2",
			version: "v1alpha2",
			options: kubeconfigHeader + "    updateDefaultKubeconfig: false\n",
			want:    map[string]bool{"updateDefaultKubeconfig": false},
		},
		{
			name:    "both omitted",
			version: "v1alpha5",
			want:    map[string]bool{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "input.yaml")
			output := filepath.Join(dir, "output.yaml")
			require.NoError(t, os.WriteFile(input, []byte(fmt.Sprintf(inputHeader, test.version)+test.options), 0600))

			cmd := NewCmdConfigMigrate()
			cmd.SetArgs([]string{input, output})
			require.NoError(t, cmd.Execute())

			data, err := os.ReadFile(output)
			require.NoError(t, err)
			var migrated struct {
				APIVersion string
				Servers    int
				Options    struct {
					K3d struct {
						Wait bool
					}
					Kubeconfig map[string]bool
				}
			}
			require.NoError(t, yaml.Unmarshal(data, &migrated))
			require.Equal(t, "k3d.io/v1alpha5", migrated.APIVersion)
			require.Equal(t, 2, migrated.Servers)
			require.True(t, migrated.Options.K3d.Wait)
			require.Equal(t, test.want, migrated.Options.Kubeconfig)
		})
	}
}
