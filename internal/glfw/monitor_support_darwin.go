// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

// Support for the monitor tests. cgo is not allowed in _test.go files, so
// the bridge lives here, behind a build tag that keeps it out of ordinary
// builds. Run the tests with `go test -tags glfwmonitor ./internal/glfw/`.

//go:build darwin && glfwmonitor

package glfw

// #include "internal_unix.h"
//
// static float waitingScale;
// static int connected;
//
// static void recordWaitingScale(GLFWmonitor* monitor, int event) {
//     if (event != GLFW_CONNECTED) {
//         return;
//     }
//     connected++;
//     _glfwPlatformGetMonitorContentScale(_glfw.monitors[0], &waitingScale, NULL);
// }
//
// // Polls the displays of this machine as if all had just been connected,
// // next to a monitor for the main display that the poll never gets to,
// // because no display has its unit number. Returns how many connected.
// static int pollWithWaitingMonitor(float* waiting, float* want) {
//     _GLFWmonitor* monitor = _glfwAllocMonitor("waiting", 0, 0);
//     monitor->ns.displayID = CGMainDisplayID();
//     monitor->ns.unitNumber = UINT32_MAX;
//     _glfw.monitors = calloc(1, sizeof(_GLFWmonitor*));
//     _glfw.monitors[0] = monitor;
//     _glfw.monitorCount = 1;
//     _glfw.callbacks.monitor = recordWaitingScale;
//     connected = 0;
//
//     _glfwPollMonitorsNS();
//
//     *waiting = waitingScale;
//     for (int i = 0; i < _glfw.monitorCount; i++) {
//         if (_glfw.monitors[i]->ns.displayID == CGMainDisplayID()) {
//             _glfwPlatformGetMonitorContentScale(_glfw.monitors[i], want, NULL);
//         }
//         _glfwFreeMonitor(_glfw.monitors[i]);
//     }
//     free(_glfw.monitors);
//     _glfw.monitors = NULL;
//     _glfw.monitorCount = 0;
//     _glfw.callbacks.monitor = NULL;
//     return connected;
// }
import "C"

// contentScaleDuringPoll returns the content scale that a monitor of the
// main display reports to the monitor callback before the poll gave it its
// screen, and the one the main display has. It reports false if this
// machine has no display that is awake.
func contentScaleDuringPoll() (got, want float32, ok bool) {
	var waiting, scale C.float
	if C.pollWithWaitingMonitor(&waiting, &scale) == 0 {
		return 0, 0, false
	}
	return float32(waiting), float32(scale), true
}
