// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin && glfwmonitor

package glfw

import "testing"

func TestContentScaleDuringPoll(t *testing.T) {
	got, want, ok := contentScaleDuringPoll()
	if !ok {
		t.Skip("no display is awake")
	}
	if got != want {
		t.Errorf("content scale of a monitor waiting for its screen = %v, want %v", got, want)
	}
}
