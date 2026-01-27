// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

import "fmt"

// APIError captures non-2xx responses from the Garage admin API.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	prefix := "garage API"
	if e.Method != "" && e.Path != "" {
		prefix = fmt.Sprintf("garage API %s %s", e.Method, e.Path)
	}
	if e.Body == "" {
		return fmt.Sprintf("%s returned status %d", prefix, e.StatusCode)
	}
	return fmt.Sprintf("%s returned status %d: %s", prefix, e.StatusCode, e.Body)
}
