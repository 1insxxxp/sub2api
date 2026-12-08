package repository

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func newPublicHostTestUpstream(t *testing.T) *httpUpstreamService {
	t.Helper()
	upstream, ok := NewHTTPUpstream(nil).(*httpUpstreamService)
	require.True(t, ok)
	return upstream
}

func TestDoPublicHostRejectsPrivateTargetBeforeSendingCredentials(t *testing.T) {
	var requests int
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	req, err := http.NewRequest(http.MethodGet, target.URL+"/v1/usage", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer secret-upstream-key")

	response, err := newPublicHostTestUpstream(t).DoPublicHost(req, "", 1, 1)
	require.Error(t, err)
	require.Nil(t, response)
	require.Zero(t, requests, "private destination must not receive the bearer credential")
}

func TestSelectPublicProbeIPRejectsMixedDNSAnswers(t *testing.T) {
	public := net.ParseIP("93.184.216.34")
	private := net.ParseIP("10.1.2.3")
	selected, err := selectPublicProbeIP([]net.IP{public, private})
	require.Error(t, err)
	require.Nil(t, selected)
}

func TestSelectPublicProbeIPRejectsNonPublicIPv6(t *testing.T) {
	for _, address := range []string{"fec0::1", "3fff::1"} {
		t.Run(address, func(t *testing.T) {
			selected, err := selectPublicProbeIP([]net.IP{net.ParseIP(address)})
			require.Error(t, err)
			require.Nil(t, selected)
		})
	}
}

func TestDoPublicHostRejectsPlainHTTPThroughForwardProxy(t *testing.T) {
	var proxyRequests int
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		proxyRequests++
		w.WriteHeader(http.StatusOK)
	}))
	defer proxy.Close()

	upstream := newPublicHostTestUpstream(t)
	upstream.resolvePublicHost = func(context.Context, string) (net.IP, error) {
		return net.ParseIP("93.184.216.34"), nil
	}
	request, err := http.NewRequest(http.MethodGet, "http://api.example.test/v1/usage", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer secret-upstream-key")

	response, err := upstream.DoPublicHost(request, proxy.URL, 1, 1)
	require.Error(t, err)
	require.Nil(t, response)
	require.Zero(t, proxyRequests)
}

func TestDoPublicHostPinsHTTPSProxyConnectTargetWithoutSendingCredentials(t *testing.T) {
	var method string
	var connectHost string
	var authorization string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		connectHost = r.Host
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()

	upstream := newPublicHostTestUpstream(t)
	upstream.resolvePublicHost = func(_ context.Context, host string) (net.IP, error) {
		require.Equal(t, "api.example.test", host)
		return net.ParseIP("93.184.216.34"), nil
	}
	request, err := http.NewRequest(http.MethodGet, "https://api.example.test/v1/usage", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer secret-upstream-key")

	response, err := upstream.DoPublicHost(request, proxy.URL, 1, 1)
	require.Error(t, err)
	require.Nil(t, response)
	require.Equal(t, http.MethodConnect, method)
	require.Equal(t, "93.184.216.34:443", connectHost, "the proxy must receive the pinned IP, never the original hostname")
	require.Empty(t, authorization, "the upstream bearer credential must not be attached to the CONNECT request")
}
