/*
 * Copyright 2026 PANTHEON.tech s.r.o.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package clientip

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRanges(t *testing.T) {
	ranges, err := ParseRanges("")
	require.NoError(t, err)
	require.Empty(t, ranges)

	ranges, err = ParseRanges(
		" 10.0.0.1, 172.16.5.9/12 ,,fd00::/8,::ffff:192.168.1.1, ::ffff:10.1.2.3/104, fe80::1%eth0 ")
	require.NoError(t, err)
	want := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.1/32"),
		netip.MustParsePrefix("172.16.0.0/12"),
		netip.MustParsePrefix("fd00::/8"),
		netip.MustParsePrefix("192.168.1.1/32"),
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("fe80::1/128"),
	}
	require.Equal(t, want, ranges)

	for _, invalid := range []string{
		"proxy.example.com", "10.0.0.1/33", "10.0.0", "10.0.0.1 10.0.0.2", "10.0.0.1/", "::ffff:10.0.0.0/95",
		"fe80::/64%eth0", "10.0.0.1:80",
	} {
		_, err = ParseRanges(invalid)
		require.Error(t, err, invalid)
	}
}

func TestInRanges(t *testing.T) {
	ranges, err := ParseRanges("10.0.0.0/8,2001:db8:1:2::/64,fd00::1")
	require.NoError(t, err)

	for _, in := range []string{"10.0.0.1", "10.255.255.255", "::ffff:10.0.0.1", "2001:db8:1:2::9", "fd00::1%eth0"} {
		require.True(t, InRanges(netip.MustParseAddr(in), ranges), in)
	}
	for _, out := range []string{"11.0.0.1", "2001:db8:1:3::1", "fd00::2", "::a00:1"} {
		require.False(t, InRanges(netip.MustParseAddr(out), ranges), out)
	}
	require.False(t, InRanges(netip.MustParseAddr("10.0.0.1"), nil))
	require.False(t, InRanges(netip.Addr{}, ranges))
}

func TestRealAddress(t *testing.T) {
	trusted, err := ParseRanges("10.0.0.0/8,fd00::1")
	require.NoError(t, err)

	cases := []struct {
		name         string
		peerIP       string
		forwardedFor []string
		want         string
	}{
		{name: "no header", peerIP: "1.2.3.4", want: "1.2.3.4"},
		{name: "header from untrusted peer is ignored", peerIP: "1.2.3.4", forwardedFor: []string{"5.6.7.8"}, want: "1.2.3.4"},
		{name: "header from trusted peer", peerIP: "10.0.0.1", forwardedFor: []string{"5.6.7.8"}, want: "5.6.7.8"},
		{name: "header from trusted IPv6 peer", peerIP: "fd00::1", forwardedFor: []string{"2001:db8::1"}, want: "2001:db8::1"},
		{name: "IPv4-mapped peer", peerIP: "::ffff:10.0.0.1", forwardedFor: []string{"5.6.7.8"}, want: "5.6.7.8"},
		{name: "peer with zone", peerIP: "fd00::1%eth0", forwardedFor: []string{"5.6.7.8"}, want: "5.6.7.8"},
		{name: "IPv4-mapped address in header", peerIP: "10.0.0.1", forwardedFor: []string{"::ffff:5.6.7.8"}, want: "5.6.7.8"},
		{name: "trusted peer without header", peerIP: "10.0.0.1", want: "10.0.0.1"},
		{name: "trusted peer with empty header", peerIP: "10.0.0.1", forwardedFor: []string{""}, want: "10.0.0.1"},
		{
			name:   "address forged by client is ignored",
			peerIP: "10.0.0.1", forwardedFor: []string{"9.9.9.9, 5.6.7.8"}, want: "5.6.7.8",
		},
		{
			name:   "chain of trusted proxies",
			peerIP: "10.0.0.1", forwardedFor: []string{"9.9.9.9, 5.6.7.8, 10.0.0.2"}, want: "5.6.7.8",
		},
		{
			// some proxies add their own header instead of appending to the one sent by the client
			name:   "address forged by client in a separate header is ignored",
			peerIP: "10.0.0.1", forwardedFor: []string{"9.9.9.9", "5.6.7.8"}, want: "5.6.7.8",
		},
		{
			name:   "multiple header values with chain of trusted proxies",
			peerIP: "10.0.0.1", forwardedFor: []string{"9.9.9.9", "5.6.7.8", "10.0.0.2"}, want: "5.6.7.8",
		},
		{
			name:   "only trusted proxies in header",
			peerIP: "10.0.0.1", forwardedFor: []string{"10.0.0.2"}, want: "10.0.0.2",
		},
		{
			name:   "malformed hop stops the search at the last valid address",
			peerIP: "10.0.0.1", forwardedFor: []string{"5.6.7.8, unknown, 10.0.0.2"}, want: "10.0.0.2",
		},
		{
			name:   "malformed rightmost hop falls back to the peer",
			peerIP: "10.0.0.1", forwardedFor: []string{"5.6.7.8, unknown"}, want: "10.0.0.1",
		},
		{name: "IPv4 address with port", peerIP: "10.0.0.1", forwardedFor: []string{"5.6.7.8:4321"}, want: "5.6.7.8"},
		{
			name:   "IPv6 address with port",
			peerIP: "10.0.0.1", forwardedFor: []string{"[2001:db8::1]:4321"}, want: "2001:db8::1",
		},
		{
			name:   "trusted proxy with port",
			peerIP: "10.0.0.1", forwardedFor: []string{"5.6.7.8, 10.0.0.2:4321"}, want: "5.6.7.8",
		},
		{name: "unparsable peer", peerIP: "bufconn", forwardedFor: []string{"5.6.7.8"}, want: "bufconn"},
		{name: "empty peer", peerIP: "", forwardedFor: []string{"5.6.7.8"}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, RealAddress(tc.peerIP, tc.forwardedFor, trusted))
		})
	}

	require.Equal(t, "10.0.0.1", RealAddress("10.0.0.1", []string{"5.6.7.8"}, nil), "no proxy is trusted by default")
}
