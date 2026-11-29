//go:build windows

package runtime

import (
	"os/exec"
	"testing"
)

func TestConfigureProcessDoesNotCreateConsoleWindow(t *testing.T) {
	cmd := exec.Command("sing-box", "run")
	configureProcess(cmd)
	if cmd.SysProcAttr == nil {
		t.Fatal("Windows process attributes were not configured")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("core process window must be hidden")
	}
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatal("core process must use CREATE_NO_WINDOW")
	}
}
