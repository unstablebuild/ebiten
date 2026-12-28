// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

// Virtual displays for the e2e tests of the packages that use GLFW, which is
// why they are exported. They exist with the e2e tag alone.

//go:build darwin && e2e

package glfw

// #include <stdint.h>
//
// void* _glfwTestCreateVirtualDisplay(uint32_t serial, uint32_t* displayID);
// void _glfwTestReleaseVirtualDisplay(void* display);
// int32_t _glfwTestPlaceDisplay(uint32_t displayID);
// int32_t _glfwTestMirrorDisplay(uint32_t displayID, uint32_t masterID);
// void _glfwTestRestoreDisplays(void);
// int _glfwTestScreenListsDisplay(uint32_t displayID);
// double _glfwTestDisplayModeScale(uint32_t displayID);
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// ErrNoVirtualDisplays is the error NewVirtualDisplay returns on a macOS that
// cannot create virtual displays.
var ErrNoVirtualDisplays = errors.New("glfw: macOS cannot create virtual displays here")

// VirtualDisplay is a display of 1280x800 pixels at a scale of 1, which macOS
// takes for one connected to the machine.
type VirtualDisplay struct {
	display unsafe.Pointer

	// ID is the CGDirectDisplayID of the display.
	ID uint32
}

// NewVirtualDisplay creates a virtual display with the given serial number.
// macOS lists it at once, but gives it no mode and AppKit no screen for it
// until a display configuration of this process takes it in: see Place. It
// goes away when this process exits, or when it is released and
// RestoreDisplays is called. It must be called from the main thread.
func NewVirtualDisplay(serial uint32) (*VirtualDisplay, error) {
	var id C.uint32_t
	display := C._glfwTestCreateVirtualDisplay(C.uint32_t(serial), &id)
	if display == nil {
		return nil, ErrNoVirtualDisplays
	}
	return &VirtualDisplay{display: display, ID: uint32(id)}, nil
}

// Place puts the display to the right of the others, in a display
// configuration of this process. Such a configuration may take the display in,
// though not always the first one. It must be called from the main thread.
func (d *VirtualDisplay) Place() error {
	if err := C._glfwTestPlaceDisplay(C.uint32_t(d.ID)); err != 0 {
		return fmt.Errorf("glfw: placing display %d: CGError %d", d.ID, err)
	}
	return nil
}

// Mirror makes the display mirror master, in a display configuration of this
// process. AppKit has no screen for a display that mirrors another. It must be
// called from the main thread.
func (d *VirtualDisplay) Mirror(master *VirtualDisplay) error {
	if err := C._glfwTestMirrorDisplay(C.uint32_t(d.ID), C.uint32_t(master.ID)); err != 0 {
		return fmt.Errorf("glfw: mirroring display %d of %d: CGError %d", d.ID, master.ID, err)
	}
	return nil
}

// Release releases the display, which stays while a display configuration of
// this process holds it: see RestoreDisplays.
func (d *VirtualDisplay) Release() {
	C._glfwTestReleaseVirtualDisplay(d.display)
}

// RestoreDisplays undoes the display configurations of this process, and with
// them the virtual displays it released. It must be called from the main
// thread.
func RestoreDisplays() {
	C._glfwTestRestoreDisplays()
}

// ScreenListsDisplay reports whether AppKit has a screen for the display. It
// must be called from the main thread.
func ScreenListsDisplay(id uint32) bool {
	return C._glfwTestScreenListsDisplay(C.uint32_t(id)) != 0
}

// DisplayModeScale returns the pixels per point of the display's current mode,
// the scale it renders at, or 0 if it has no mode.
func DisplayModeScale(id uint32) float64 {
	return float64(C._glfwTestDisplayModeScale(C.uint32_t(id)))
}
