package studio

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"

	"gopdf/internal/prefs"
)

// MCPEnabled reports whether this launch should run the MCP server that
// lets AI agents see and drive GoPDF. It is on unless turned off in the
// Tools menu; Giode starts the server with the window, so it reads the
// saved choice before one opens.
func MCPEnabled() bool {
	return !settings.Value(keyPrefs, prefs.Prefs{}).MCPOff
}

// toggleMCP flips the saved choice. Giode starts or skips the server
// when the window opens, so it takes effect on the next launch.
func (s *Studio) toggleMCP() {
	on := s.memory.prefs.MCPOff // turning it on when it was off
	s.memory.setMCP(s, on)
	running := s.win.MCPAddress() != ""
	switch {
	case on && running, !on && !running:
		s.toasts.Show(giode.ToastInfo, mcpStateText(on))
	case on:
		s.toasts.Show(giode.ToastInfo, "AI agents can connect after GoPDF restarts.")
	default:
		s.toasts.Show(giode.ToastInfo, "AI agents can connect until GoPDF restarts.")
	}
}

func mcpStateText(on bool) string {
	if on {
		return "AI agents can connect."
	}
	return "AI agents can't connect."
}
