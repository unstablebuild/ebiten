// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build !android && !ios && !js && !nintendosdk && !playstation5

package ui

import (
	"errors"
	"math"
	"testing"
)

func TestValidContentScale(t *testing.T) {
	type reading struct {
		scale float32
		err   error
	}
	nan := float32(math.NaN())
	cases := []struct {
		name     string
		readings []reading
		want     float64
	}{
		{"valid", []reading{{scale: 2}}, 2},
		{"fractional", []reading{{scale: 1.5}}, 1.5},
		{"zero", []reading{{scale: 0}}, 1},
		{"not a number", []reading{{scale: nan}}, 1},
		{"negative", []reading{{scale: -1}}, 1},
		{"error", []reading{{err: errors.New("no screen")}}, 1},
		{"valid after zero", []reading{{scale: 0}, {scale: 2}}, 2},
		{"valid after not a number", []reading{{scale: nan}, {scale: 2}}, 2},
		{"valid after error", []reading{{err: errors.New("no screen")}, {scale: 2}}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got := validContentScale(func() (float32, float32, error) {
				r := tc.readings[calls]
				if calls < len(tc.readings)-1 {
					calls++
				}
				return r.scale, r.scale, r.err
			})
			if got != tc.want {
				t.Errorf("validContentScale() = %v, want %v", got, tc.want)
			}
		})
	}
}
