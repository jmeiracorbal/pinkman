//go:build linux || darwin

package opencode
import("os";"os/exec";"syscall";"errors")
func configureProcess(cmd *exec.Cmd){
 cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
 cmd.Cancel=func()error{e:=syscall.Kill(-cmd.Process.Pid,syscall.SIGKILL);if errors.Is(e,syscall.ESRCH){return os.ErrProcessDone};return e}
}
