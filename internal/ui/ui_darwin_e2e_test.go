// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

// macOS has no headless window server to run these against: they show
// windows on the screen, move the cursor and connect displays of whoever is
// at the machine, which the e2e tag stands for.

//go:build darwin && !ios && e2e

package ui

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/hajimehoshi/ebiten/v2/internal/cocoa"
	"github.com/hajimehoshi/ebiten/v2/internal/glfw"
)

func TestMain(m *testing.M) {
	// Tests run on goroutines of their own, and AppKit serves windows on
	// the main thread alone. The package locked this goroutine to it.
	code := make(chan int)
	go func() { code <- m.Run() }()
	for {
		select {
		case f := <-mainThreadCalls:
			f()
		case c := <-code:
			os.Exit(c)
		}
	}
}

func TestCursorOutside(t *testing.T) {
	var (
		u             *UserInterface
		window        objc.ID
		origin        image.Point
		width, height int
		// cursor is where the cursor was on the screen before the test.
		cursor cocoa.CGPoint
	)
	onMainThread(t, func() error {
		u = &UserInterface{}
		if err := u.init(); err != nil {
			return fmt.Errorf("init: %w", err)
		}
		u.setRunning(true)

		// The window takes no focus from whoever is at the machine, so
		// it floats to stay above the windows of the application that
		// has it.
		hints := []struct {
			hint  glfw.Hint
			value int
		}{
			{glfw.ClientAPI, glfw.NoAPI},
			{glfw.Focused, glfw.False},
			{glfw.FocusOnShow, glfw.False},
			{glfw.Floating, glfw.True},
		}
		for _, h := range hints {
			if err := glfw.WindowHint(h.hint, h.value); err != nil {
				return fmt.Errorf("WindowHint: %w", err)
			}
		}
		if err := u.createWindow(); err != nil {
			return fmt.Errorf("createWindow: %w", err)
		}
		if err := u.window.SetPos(200, 150); err != nil {
			return fmt.Errorf("SetPos: %w", err)
		}
		x, y, err := u.window.GetPos()
		if err != nil {
			return fmt.Errorf("GetPos: %w", err)
		}
		origin = image.Pt(x, y)
		if width, height, err = u.window.GetSize(); err != nil {
			return fmt.Errorf("GetSize: %w", err)
		}
		cx, cy, err := u.window.GetCursorPos()
		if err != nil {
			return fmt.Errorf("GetCursorPos: %w", err)
		}
		cursor = cocoa.CGPoint{X: float64(x) + cx, Y: float64(y) + cy}
		m, ok, err := u.currentMonitor()
		if err != nil || !ok {
			return fmt.Errorf("currentMonitor() = %v, %v, %v", m, ok, err)
		}
		// With the screen as large as the window, cursor positions are
		// in the window's own coordinates.
		s := m.DeviceScaleFactor()
		u.context = &context{
			screenWidth: float64(width) * s, screenHeight: float64(height) * s,
			offscreenWidth: float64(width), offscreenHeight: float64(height),
		}
		w, err := u.window.GetCocoaWindow()
		if err != nil {
			return fmt.Errorf("GetCocoaWindow: %w", err)
		}
		window = objc.ID(w)
		return nil
	})
	t.Cleanup(func() { onMainThread(t, glfw.Terminate) })
	// The cursor belongs to whoever is at the machine.
	t.Cleanup(func() { cgWarpMouseCursorPosition(cursor) })

	// cursorAt moves the cursor to a position relative to the window, and
	// waits for it to be reported there, outside the window or not. The
	// window server shows and orders windows asynchronously, and whoever
	// is at the machine moves the cursor too.
	cursorAt := func(at image.Point, outside bool) error {
		deadline := time.Now().Add(2 * time.Second)
		for {
			p := origin.Add(at)
			cgWarpMouseCursorPosition(cocoa.CGPoint{X: float64(p.X), Y: float64(p.Y)})
			if err := glfw.PollEvents(); err != nil {
				return fmt.Errorf("PollEvents: %w", err)
			}
			if err := u.updateInputStateImpl(); err != nil {
				return fmt.Errorf("updateInputStateImpl: %w", err)
			}
			s := &u.inputState
			if s.CursorOutside == outside && s.CursorX == float64(at.X) && s.CursorY == float64(at.Y) {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("CursorOutside = %v at %v, %v; want %v at %v", s.CursorOutside, s.CursorX, s.CursorY, outside, at)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	other := image.Rect(50, 50, 250, 250)
	// A position on the window that other does not cover and no case below
	// uses.
	onWindow := image.Pt(400, 300)
	tests := []struct {
		name string
		// at is the cursor position relative to the window.
		at image.Point
		// otherWindow shows another window above the window, over other.
		// With noInput it lets the mouse through, as an overlay does.
		otherWindow bool
		noInput     bool
		// otherCloses closes the other window once the cursor is under it.
		otherCloses bool
		// hidden hides the window, for good.
		hidden  bool
		outside bool
	}{
		{name: "on the window", at: image.Pt(100, 100)},
		{name: "on the window's first pixel", at: image.Pt(0, 0)},
		{name: "on the window's last column", at: image.Pt(width-1, 100)},
		{name: "on the window's last row", at: image.Pt(100, height-1)},
		{name: "on the window's last pixel", at: image.Pt(width-1, height-1)},
		{name: "past the window's right edge", at: image.Pt(width, 100), outside: true},
		{name: "past the window's bottom edge", at: image.Pt(100, height), outside: true},
		{name: "left of the window", at: image.Pt(-1, 100), outside: true},
		{name: "on the window's title bar", at: image.Pt(100, -10), outside: true},
		{name: "far from the window", at: image.Pt(-150, -100), outside: true},
		{name: "under another window", at: image.Pt(100, 100), otherWindow: true, outside: true},
		{name: "on the last pixel under another window", at: image.Pt(249, 249), otherWindow: true, outside: true},
		{name: "beside another window", at: image.Pt(250, 250), otherWindow: true},
		{name: "under a window that takes no input", at: image.Pt(100, 100), otherWindow: true, noInput: true},
		{name: "where another window was", at: image.Pt(100, 100), otherWindow: true, otherCloses: true},
		{name: "where the hidden window was", at: image.Pt(100, 100), hidden: true, outside: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			onMainThread(t, func() error {
				// Every case starts from the window, so that a cursor
				// still reported there shows.
				if err := cursorAt(onWindow, false); err != nil {
					return fmt.Errorf("to begin with, on the window: %w", err)
				}

				closeOther := func() {}
				if tt.otherWindow {
					w := showWindowAbove(window, other, tt.noInput)
					closeOther = func() { w.Send(objc.RegisterName("close")) }
				}
				defer func() { closeOther() }()
				if tt.hidden {
					if err := u.window.Hide(); err != nil {
						return fmt.Errorf("Hide: %w", err)
					}
				}

				if tt.otherCloses {
					if err := cursorAt(tt.at, true); err != nil {
						return fmt.Errorf("under the other window: %w", err)
					}
					closeOther()
					closeOther = func() {}
				}
				return cursorAt(tt.at, tt.outside)
			})
		})
	}
}

func TestDeviceScaleFactorWhenDisplayConnects(t *testing.T) {
	// UserInterface.init runs once in a process, and TestCursorOutside runs
	// it, so the test runs in a process of its own. Its virtual displays go
	// away with it, should the test fail halfway.
	const ownProcess = "EBITENGINE_TEST_OWN_PROCESS"
	if os.Getenv(ownProcess) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), ownProcess+"=1")
		out, err := cmd.CombinedOutput()
		t.Logf("%s", out)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(out, []byte("--- SKIP")) {
			t.Skip("skipped in its own process")
		}
		return
	}

	var (
		displays []*glfw.VirtualDisplay
		skip     error
	)
	t.Cleanup(func() {
		onMainThread(t, func() error {
			for _, d := range displays {
				d.Release()
			}
			glfw.RestoreDisplays()
			return nil
		})
	})
	onMainThread(t, func() error {
		u := &UserInterface{}
		if err := u.init(); err != nil {
			return fmt.Errorf("init: %w", err)
		}

		monitorOf := func(id uint32) (*Monitor, error) {
			for _, m := range theMonitors.append(nil) {
				cid, err := m.m.GetCocoaMonitor()
				if err != nil {
					return nil, fmt.Errorf("GetCocoaMonitor: %w", err)
				}
				if uint32(cid) == id {
					return m, nil
				}
			}
			return nil, nil
		}
		// waitFor waits for cond, the events that macOS sends on a display
		// change coming in meanwhile.
		waitFor := func(cond func() (bool, error), each func() error) error {
			deadline := time.Now().Add(5 * time.Second)
			for {
				ok, err := cond()
				if ok || err != nil {
					return err
				}
				if time.Now().After(deadline) {
					return os.ErrDeadlineExceeded
				}
				if each != nil {
					if err := each(); err != nil {
						return err
					}
				}
				if err := glfw.WaitEventsTimeout(0.1); err != nil {
					return fmt.Errorf("WaitEventsTimeout: %w", err)
				}
			}
		}
		notTakenIn := errors.New("macOS took no virtual display in")
		// connect connects a display and waits for the monitor callback to
		// give it a monitor.
		connect := func(serial uint32) (*glfw.VirtualDisplay, error) {
			d, err := glfw.NewVirtualDisplay(serial)
			if err != nil {
				return nil, err
			}
			displays = append(displays, d)
			// CoreGraphics may not list the display as online yet, and
			// fails to place it until it does.
			var placeErr error
			err = waitFor(func() (bool, error) {
				m, err := monitorOf(d.ID)
				return m != nil, err
			}, func() error {
				placeErr = d.Place()
				return nil
			})
			if errors.Is(err, os.ErrDeadlineExceeded) {
				if placeErr != nil {
					return nil, placeErr
				}
				if !glfw.ScreenListsDisplay(d.ID) {
					return nil, notTakenIn
				}
				return nil, fmt.Errorf("no monitor for display %d, which AppKit has a screen for", d.ID)
			}
			return d, err
		}

		master, err := connect(1)
		if errors.Is(err, glfw.ErrNoVirtualDisplays) || errors.Is(err, notTakenIn) {
			skip = err
			return nil
		}
		if err != nil {
			return err
		}
		mirror, err := connect(2)
		if err != nil {
			return err
		}
		if err := mirror.Mirror(master); err != nil {
			return err
		}
		if err := waitFor(func() (bool, error) { return !glfw.ScreenListsDisplay(mirror.ID), nil }, nil); err != nil {
			return fmt.Errorf("AppKit still has a screen for display %d, which mirrors %d: %w", mirror.ID, master.ID, err)
		}

		// The monitor callback for this display reads the scale of the
		// mirror too, which has no screen.
		if _, err := connect(3); err != nil {
			return err
		}
		if glfw.ScreenListsDisplay(mirror.ID) {
			return fmt.Errorf("AppKit has a screen again for display %d, which mirrors %d", mirror.ID, master.ID)
		}
		if m, err := monitorOf(mirror.ID); m == nil || err != nil {
			return fmt.Errorf("no monitor for display %d, which mirrors %d: %v", mirror.ID, master.ID, err)
		}

		for _, m := range theMonitors.append(nil) {
			id, err := m.m.GetCocoaMonitor()
			if err != nil {
				return fmt.Errorf("GetCocoaMonitor: %w", err)
			}
			if got, want := m.DeviceScaleFactor(), glfw.DisplayModeScale(uint32(id)); got != want {
				t.Errorf("DeviceScaleFactor() of display %d = %v, want %v", id, got, want)
			}
		}
		return nil
	})
	if skip != nil {
		t.Skip(skip)
	}
}

var mainThreadCalls = make(chan func())

// onMainThread runs f on the main thread and fails the test with the error
// it returns, if any.
func onMainThread(t *testing.T, f func() error) {
	t.Helper()

	done := make(chan error)
	mainThreadCalls <- func() { done <- f() }
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// cgWarpMouseCursorPosition moves the cursor to a position on the screen, in
// the coordinates of the window positions GLFW reports.
var cgWarpMouseCursorPosition func(pos cocoa.CGPoint) int32

func init() {
	coreGraphics, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	purego.RegisterLibFunc(&cgWarpMouseCursorPosition, coreGraphics, "CGWarpMouseCursorPosition")
}

// showWindowAbove shows a window above window, over r in the coordinates of
// its content area, and returns it. With noInput the window ignores the
// mouse, so the pointer falls through it.
func showWindowAbove(window objc.ID, r image.Rectangle, noInput bool) objc.ID {
	sel := objc.RegisterName

	// AppKit measures from the bottom of the screen up.
	frame := cocoa.NSWindow{ID: window}.Frame()
	content := objc.Send[cocoa.NSRect](window, sel("contentRectForFrameRect:"), frame)
	rect := cocoa.NSRect{
		Origin: cocoa.NSPoint{
			X: content.Origin.X + float64(r.Min.X),
			Y: content.Origin.Y + content.Size.Height - float64(r.Max.Y),
		},
		Size: cocoa.NSSize{Width: float64(r.Dx()), Height: float64(r.Dy())},
	}

	const (
		borderless = 0
		buffered   = 2
	)
	other := objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")).
		Send(sel("initWithContentRect:styleMask:backing:defer:"), rect, borderless, buffered, false)
	other.Send(sel("setLevel:"), window.Send(sel("level"))+1)
	other.Send(sel("setIgnoresMouseEvents:"), noInput)
	// The application is not active, and need not be.
	other.Send(sel("orderFrontRegardless"))
	return other
}
