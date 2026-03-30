// Package application provides helper utilities for application services.
// [traces-to: US-INC-01.1.02, US-INC-01.1.04]
package application

import "github.com/vmihailenco/msgpack/v5"

// msgpackUnmarshal is a package-level wrapper for msgpack.Unmarshal to avoid
// importing msgpack in every service file.
func msgpackUnmarshal(data []byte, v interface{}) error {
	return msgpack.Unmarshal(data, v)
}
