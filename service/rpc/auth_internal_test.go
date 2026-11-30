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

package rpc

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

func TestClientIP(t *testing.T) {
	trustedProxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.5/32")}

	cases := []struct {
		name           string
		trustedProxies []netip.Prefix
		peerIP         string // empty means that the context has no peer
		forwardedFor   []string
		want           string
	}{
		{
			name: "unknown peer",
			want: "",
		},
		{
			name:           "unknown peer with trusted proxies",
			trustedProxies: trustedProxies,
			want:           "",
		},
		{
			name:         "no proxy is trusted by default",
			peerIP:       "10.0.0.1",
			forwardedFor: []string{"5.6.7.8"},
			want:         "10.0.0.1",
		},
		{
			name:           "address from trusted proxy",
			trustedProxies: trustedProxies,
			peerIP:         "10.0.0.1",
			forwardedFor:   []string{"5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "forged address is ignored",
			trustedProxies: trustedProxies,
			peerIP:         "10.0.0.1",
			forwardedFor:   []string{"9.9.9.9, 5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "forged address in a separate value is ignored",
			trustedProxies: trustedProxies,
			peerIP:         "10.0.0.1",
			forwardedFor:   []string{"9.9.9.9", "5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies",
			trustedProxies: trustedProxies,
			peerIP:         "172.16.0.5",
			forwardedFor:   []string{"5.6.7.8, 10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies with forged address",
			trustedProxies: trustedProxies,
			peerIP:         "172.16.0.5",
			forwardedFor:   []string{"9.9.9.9, 5.6.7.8, 10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies, each adding a separate value",
			trustedProxies: trustedProxies,
			peerIP:         "172.16.0.5",
			forwardedFor:   []string{"9.9.9.9", "5.6.7.8", "10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain with only trusted proxies",
			trustedProxies: trustedProxies,
			peerIP:         "172.16.0.5",
			forwardedFor:   []string{"10.0.0.2"},
			want:           "10.0.0.2",
		},
		{
			name:           "trusted proxy without forwardedFor metadata",
			trustedProxies: trustedProxies,
			peerIP:         "10.0.0.1",
			want:           "10.0.0.1",
		},
		{
			name:           "untrusted peer cannot set the address",
			trustedProxies: trustedProxies,
			peerIP:         "1.2.3.4",
			forwardedFor:   []string{"5.6.7.8"},
			want:           "1.2.3.4",
		},
		{
			name:           "IPv6 peer",
			trustedProxies: trustedProxies,
			peerIP:         "2001:db8::1",
			want:           "2001:db8::1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &VpnCServer{trustedProxies: tc.trustedProxies}
			ctx := context.Background()
			if tc.peerIP != "" {
				ctx = peer.NewContext(ctx, &peer.Peer{
					Addr: &net.TCPAddr{
						IP:   net.ParseIP(tc.peerIP),
						Port: 12345,
					},
				})
			}
			if tc.forwardedFor != nil {
				ctx = metadata.NewIncomingContext(ctx, metadata.MD{
					"x-forwarded-for": tc.forwardedFor,
				})
			}
			require.Equal(t, tc.want, s.clientIP(ctx))
		})
	}
}
