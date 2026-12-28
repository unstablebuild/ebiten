# Tests for the parts of the fork that diverge from upstream Ebitengine.
# Upstream's own suite is not run here: it needs a display and a GPU.

.PHONY: test test-e2e build-windows

# The keyboard-layout tests link Carbon to load layouts the user has not
# enabled, and the monitor tests need a cgo bridge into GLFW, so they sit
# behind build tags rather than in every build.
test:
	go test -tags glfwlayout,glfwmonitor ./internal/ui/ ./internal/glfw/ ./

# On Linux this needs a headless X server, setxkbmap, and the window managers
# and the Wayland compositor the cursor tests run under:
#   apt install xvfb x11-xkb-utils twm openbox sway xwayland foot
# A test whose programs are missing is skipped, as are those that need sway
# when run as root, which sway refuses. On macOS the tests show windows, move
# the cursor and briefly connect virtual displays on the machine of whoever
# runs them.
test-e2e:
	go test -tags e2e ./internal/glfw/ ./internal/ui/

build-windows:
	GOOS=windows go build ./internal/glfw/