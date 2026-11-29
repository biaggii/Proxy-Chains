//go:build windows

package runtime

import (
	"os"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// Keep external proxy cores attached to the application's redirected stdout
// and stderr without opening a separate Windows console window.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
func terminateProcess(process *os.Process) error { return process.Kill() }
func killProcess(process *os.Process) error      { return process.Kill() }
