// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

import "fmt"

// APIError captures non-2xx responses from the Garage admin API.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("garage API returned status %d", e.StatusCode)
	}
	return fmt.Sprintf("garage API returned status %d: %s", e.StatusCode, e.Body)
}
