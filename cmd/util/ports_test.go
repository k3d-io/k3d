package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ParsePortExposureSpec_PortMatchEnforcement(t *testing.T) {

	r, err := ParsePortExposureSpec("9999", "1111", false)
	require.Nil(t, err)
	require.Equal(t, string(r.Port), "1111/tcp")
	require.Equal(t, string(r.Binding.HostPort), "9999")

	r, err = ParsePortExposureSpec("9999", "1111", true)
	require.Nil(t, err)
	require.Equal(t, string(r.Port), "9999/tcp")
	require.Equal(t, string(r.Binding.HostPort), "9999")

	r, err = ParsePortExposureSpec("random", "1", false)
	require.Nil(t, err)
	require.NotEqual(t, strings.Split(string(r.Port), "/")[0], string(r.Binding.HostPort))

	r, err = ParsePortExposureSpec("random", "", true)
	require.Nil(t, err)
	require.Equal(t, strings.Split(string(r.Port), "/")[0], string(r.Binding.HostPort))
}

func Test_ParsePortExposureSpec_HostIPAndColon(t *testing.T) {
	t.Run("missing colon between IPv4 and port is rejected", func(t *testing.T) {
		_, err := ParsePortExposureSpec("127.0.0.16443", "6443", false)
		require.Error(t, err)
	})

	t.Run("IPv4 with colon parses as HostIP without DNS lookup", func(t *testing.T) {
		r, err := ParsePortExposureSpec("127.0.0.1:6443", "6443", false)
		require.NoError(t, err)
		require.Equal(t, "127.0.0.1", r.Binding.HostIP)
		require.Equal(t, "6443", r.Binding.HostPort)
		require.Equal(t, "6443/tcp", string(r.Port))
		require.Empty(t, r.Host)
	})

	t.Run("hostname with colon sets Host and resolves HostIP", func(t *testing.T) {
		r, err := ParsePortExposureSpec("localhost:6443", "6443", false)
		require.NoError(t, err)
		require.Equal(t, "localhost", r.Host)
		require.Equal(t, "127.0.0.1", r.Binding.HostIP)
		require.Equal(t, "6443", r.Binding.HostPort)
	})
}
