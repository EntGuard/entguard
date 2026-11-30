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

// Package clientip handles determining the real IP address of a client connected
// through trusted proxies and matching addresses against lists of IP ranges.
package clientip

import (
	"fmt"
	"net/netip"
	"strings"
)

// ForwardedForHeader is the HTTP header (REST) and the metadata key (gRPC) in which proxies report the addresses
// of the clients. Both HTTP and gRPC treat it as case-insensitive.
const ForwardedForHeader = "x-forwarded-for"

// ParseRanges parses a comma separated list of IP addresses and CIDR ranges. A single address is returned as
// a range containing only that address.
func ParseRanges(list string) ([]netip.Prefix, error) {
	var ranges []netip.Prefix
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		r, err := parseRange(item)
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, r)
	}
	return ranges, nil
}

func parseRange(item string) (netip.Prefix, error) {
	if !strings.Contains(item, "/") {
		addr, err := netip.ParseAddr(item)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("%q is neither an IP address nor a CIDR range", item)
		}
		addr = Normalize(addr)
		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}

	prefix, err := netip.ParsePrefix(item)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("%q is neither an IP address nor a CIDR range", item)
	}
	addr, bits := prefix.Addr(), prefix.Bits()
	if addr.Is4In6() {
		// addresses are compared in their unmapped form, so the range must be converted to an IPv4 range
		const mappedPrefixLen = 96
		if bits < mappedPrefixLen {
			return netip.Prefix{}, fmt.Errorf("IPv4-mapped CIDR range %q must have prefix length at least %d",
				item, mappedPrefixLen)
		}
		addr, bits = addr.Unmap(), bits-mappedPrefixLen
	}
	return netip.PrefixFrom(addr, bits).Masked(), nil
}

// RealAddress returns the IP address of the client. The peerIP is the address of the directly connected peer and
// forwardedFor are the values of the X-Forwarded-For header. Each value can contain multiple comma separated
// addresses and multiple values are handled as if they were joined by commas.
//
// The header is considered only if the peer is a trusted proxy, otherwise it could be forged by the client.
// The header is read from the right (from the address added by the closest proxy) and the first address that
// is not a trusted proxy is returned, because everything to the left of it could have been sent by the client.
// If all the addresses in the header are trusted proxies, the leftmost one is returned.
// If the header contains a malformed address, the last valid address to its right (or the peer) is returned.
func RealAddress(peerIP string, forwardedFor []string, trustedProxies []netip.Prefix) string {
	lastValid, err := netip.ParseAddr(peerIP)
	if err != nil || !InRanges(lastValid, trustedProxies) {
		return peerIP
	}

	hops := strings.Split(strings.Join(forwardedFor, ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		current := strings.TrimSpace(hops[i])
		if current == "" {
			continue
		}
		addr, ok := parseHop(current)
		if !ok {
			break
		}
		lastValid = addr
		if !InRanges(lastValid, trustedProxies) {
			break
		}
	}
	return lastValid.String()
}

// parseHop parses one address of the X-Forwarded-For header. Some proxies add also the port of the client.
func parseHop(hop string) (netip.Addr, bool) {
	if addr, err := netip.ParseAddr(hop); err == nil {
		return Normalize(addr), true
	}
	if addrPort, err := netip.ParseAddrPort(hop); err == nil {
		return Normalize(addrPort.Addr()), true
	}
	return netip.Addr{}, false
}

func Normalize(addr netip.Addr) netip.Addr {
	return addr.Unmap().WithZone("")
}

// InRanges reports whether the address is in any of the ranges. An IPv4-mapped IPv6 address is matched as
// the IPv4 address. IPv6 zone is ignored.
func InRanges(address netip.Addr, ranges []netip.Prefix) bool {
	addr := Normalize(address)
	for _, r := range ranges {
		if r.Contains(addr) {
			return true
		}
	}
	return false
}
