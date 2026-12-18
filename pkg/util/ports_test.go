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

	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/assert"
)

func TestIsPortBindingEqual(t *testing.T) {
	tests := []struct {
		name string
		a    nat.PortBinding
		b    nat.PortBinding
		want bool
	}{
		{
			name: "identical custom IPv4 host IP",
			a:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8080"},
			want: true,
		},
		{
			name: "identical IPv6 host IP",
			a:    nat.PortBinding{HostIP: "::1", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "::1", HostPort: "8080"},
			want: true,
		},
		{
			name: "equivalent loopback and wildcard host IPs",
			a:    nat.PortBinding{HostIP: "127.0.0.1", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "0.0.0.0", HostPort: "8080"},
			want: true,
		},
		{
			name: "equivalent empty and localhost host IPs",
			a:    nat.PortBinding{HostIP: "", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "localhost", HostPort: "8080"},
			want: true,
		},
		{
			name: "different custom host IPs",
			a:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "192.168.1.11", HostPort: "8080"},
			want: false,
		},
		{
			name: "custom host IP vs wildcard",
			a:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "0.0.0.0", HostPort: "8080"},
			want: false,
		},
		{
			name: "different host ports",
			a:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8080"},
			b:    nat.PortBinding{HostIP: "192.168.1.10", HostPort: "8081"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsPortBindingEqual(tt.a, tt.b))
		})
	}
}
