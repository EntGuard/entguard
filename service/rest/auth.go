/*
 * Copyright 2021 PANTHEON.tech s.r.o.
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
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"github.com/entguard/entguard/pkg/clientip"
	"github.com/entguard/entguard/pkg/httpconst"
	"github.com/entguard/entguard/service/api/v1"
	"github.com/entguard/entguard/service/user"
)

const (
	basicAuthType = "basic"
	jwtAuthType   = "jwt"
)

var (
	ErrAuthenticationFailed = errors.New("authentication failed")
	ErrTooManyAttempts      = errors.New("too many failed login attempts, try again later")
)

func (s *Server) basicAuth(c *gin.Context) (*api.User, error) {
	username, password, ok := c.Request.BasicAuth()
	if !ok {
		return nil, fmt.Errorf("%w: invalid or missing basicAuth", ErrAuthenticationFailed)
	}

	ip := s.clientIP(c)
	wait := s.loginGuard.CheckWaitAndRecordFailedAttempt(username, ip, false)
	if wait > 0 {
		s.logger.WithFields(log.Fields{
			"username": username,
			"ip":       ip,
		}).Info("Login attempt temporarily blocked because of too many failed attempts")
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		return nil, ErrTooManyAttempts
	}

	u, err := s.userManager.GetUserByNameAndPassword(c.Request.Context(), username, password)
	if err != nil {
		if err == user.ErrUserNotFound {
			return nil, fmt.Errorf("%w: unknown user name or bad password", ErrAuthenticationFailed)
		}
		s.loginGuard.RevertAttempt(username, ip, false)
		return nil, err
	}
	s.loginGuard.RecordSuccessfulAttempt(username, ip, false)
	return u, nil
}

// clientIP returns the IP address of the client. It is the address of the connected peer, unless the peer is
// a trusted proxy that reports the real address in X-Forwarded-For header.
func (s *Server) clientIP(c *gin.Context) string {
	forwardedFor := c.Request.Header.Values(clientip.ForwardedForHeader)
	return clientip.RealAddress(c.RemoteIP(), forwardedFor, s.cfg.TrustedProxies)
}

func (s *Server) jwtAuth(c *gin.Context) (*api.User, error) {
	r := c.Request
	reqToken := r.Header.Get(httpconst.Authorization)
	if reqToken == "" {
		return nil, fmt.Errorf("%w: missing Authorization header", ErrAuthenticationFailed)
	}

	splitToken := strings.Split(reqToken, "Bearer")
	if len(splitToken) != 2 {
		return nil, fmt.Errorf("%w: bad Authorization header", ErrAuthenticationFailed)
	}

	reqToken = strings.TrimSpace(splitToken[1])

	username, err := s.getUsernameFromToken(reqToken)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid token", ErrAuthenticationFailed)
	}
	u, err := s.userManager.GetUserByName(r.Context(), username)
	if err != nil {
		if err == user.ErrUserNotFound {
			return nil, fmt.Errorf("%w: invalid token", ErrAuthenticationFailed)
		}
		return nil, err
	}
	return u, nil
}

func (s *Server) getUsernameFromToken(token string) (string, error) {
	username, err := s.tokenProvider.ValidateToken(token)
	if err != nil {
		return "", err
	}
	return username, nil
}

func (s *Server) getTokenForUser(ctx context.Context, username, password string) (string, error) {
	u, err := s.userManager.GetUserByNameAndPassword(ctx, username, password)
	if err != nil {
		return "", err
	}
	if !u.IsAdmin {
		return "", user.ErrUserNotFound
	}
	token, err := s.tokenProvider.CreateToken(username)
	if err != nil {
		return "", err
	}
	s.logger.Debug("A new JWT issued")

	return token, nil
}
