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

package rest

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/entguard/entguard/service/config"
)

func TestClientIP(t *testing.T) {
	trustedProxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.5/32")}

	cases := []struct {
		name           string
		trustedProxies []netip.Prefix
		remoteAddr     string
		forwardedFor   []string
		want           string
	}{
		{
			name:         "no proxy is trusted by default",
			remoteAddr:   "10.0.0.1:1234",
			forwardedFor: []string{"5.6.7.8"},
			want:         "10.0.0.1",
		},
		{
			name:           "address from trusted proxy",
			trustedProxies: trustedProxies,
			remoteAddr:     "10.0.0.1:1234",
			forwardedFor:   []string{"5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "forged address is ignored",
			trustedProxies: trustedProxies,
			remoteAddr:     "10.0.0.1:1234",
			forwardedFor:   []string{"9.9.9.9, 5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "forged address in a separate header is ignored",
			trustedProxies: trustedProxies,
			remoteAddr:     "10.0.0.1:1234",
			forwardedFor:   []string{"9.9.9.9", "5.6.7.8"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies",
			trustedProxies: trustedProxies,
			remoteAddr:     "172.16.0.5:1234",
			forwardedFor:   []string{"5.6.7.8, 10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies with forged address",
			trustedProxies: trustedProxies,
			remoteAddr:     "172.16.0.5:1234",
			forwardedFor:   []string{"9.9.9.9, 5.6.7.8, 10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain of trusted proxies, each adding a separate header",
			trustedProxies: trustedProxies,
			remoteAddr:     "172.16.0.5:1234",
			forwardedFor:   []string{"9.9.9.9", "5.6.7.8", "10.0.0.2"},
			want:           "5.6.7.8",
		},
		{
			name:           "chain with only trusted proxies",
			trustedProxies: trustedProxies,
			remoteAddr:     "172.16.0.5:1234",
			forwardedFor:   []string{"10.0.0.2"},
			want:           "10.0.0.2",
		},
		{
			name:           "trusted proxy without forwardedFor header",
			trustedProxies: trustedProxies,
			remoteAddr:     "10.0.0.1:1234",
			want:           "10.0.0.1",
		},
		{
			name:           "untrusted peer cannot set the address",
			trustedProxies: trustedProxies,
			remoteAddr:     "1.2.3.4:1234",
			forwardedFor:   []string{"5.6.7.8"},
			want:           "1.2.3.4",
		},
		{
			name:           "IPv6 peer",
			trustedProxies: trustedProxies,
			remoteAddr:     "[2001:db8::1]:1234",
			want:           "2001:db8::1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &Server{cfg: &config.RESTServerConfig{TrustedProxies: tc.trustedProxies}}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			c.Request.RemoteAddr = tc.remoteAddr
			for _, value := range tc.forwardedFor {
				c.Request.Header.Add("X-Forwarded-For", value)
			}
			require.Equal(t, tc.want, s.clientIP(c))
		})
	}
}
