//go:build !linux && !darwin

package opencode
import "os/exec"
func configureProcess(cmd *exec.Cmd){ }
