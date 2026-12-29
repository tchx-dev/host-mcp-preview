package process

import (
	"github.com/creack/pty"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"syscall"
)

type Process struct {
	cmd    *exec.Cmd
	Input  io.WriteCloser
	reader *os.File
}

func Start(command, cwd string, tty bool, output io.Writer) (*Process, error) {
	cmd := exec.Command("bash", "-c", command)
	cmd.Dir = cwd
	env, err := userEnvironment(tty)
	if err != nil {
		return nil, err
	}
	cmd.Env = env
	p := &Process{cmd: cmd}
	if tty {
		f, e := pty.Start(cmd)
		if e != nil {
			return nil, e
		}
		p.Input = f
		p.reader = f
	} else {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Stdout = output
		cmd.Stderr = output
		in, e := cmd.StdinPipe()
		if e != nil {
			return nil, e
		}
		p.Input = in
		if e = cmd.Start(); e != nil {
			in.Close()
			return nil, e
		}
	}
	return p, nil
}
func (p *Process) Wait(output io.Writer) (int, error) {
	if p.reader != nil {
		io.Copy(output, p.reader)
	}
	e := p.cmd.Wait()
	return p.cmd.ProcessState.ExitCode(), e
}
func (p *Process) Kill() error { return syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL) }

func (p *Process) PID() int { return p.cmd.Process.Pid }

// userEnvironment provides a usable user context without copying service secrets.
func userEnvironment(tty bool) ([]string, error) {
	u, err := user.Current()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(u.HomeDir, ".local", "bin") + ":" + filepath.Join(u.HomeDir, "bin") + ":/usr/local/bin:/usr/bin:/bin"
	env := []string{"HOME=" + u.HomeDir, "USER=" + u.Username, "LOGNAME=" + u.Username, "PATH=" + path, "SHELL=/bin/bash", "LANG=C.UTF-8"}
	if tty {
		env = append(env, "TERM=xterm-256color")
	} else {
		env = append(env, "TERM=dumb")
	}
	return env, nil
}
