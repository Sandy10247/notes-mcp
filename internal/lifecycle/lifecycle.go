package lifecycle

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sandilya/notes-mcp/internal/config"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
)

func Start(cfg config.Config) error {
	if pid, running, err := readRunningPID(cfg.PIDFile); err != nil {
		return err
	} else if running {
		return errs.AlreadyRunning(pid)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.PIDFile), constants.RunDirMode); err != nil {
		return errs.Lifecycle(err)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), constants.RunDirMode); err != nil {
		return errs.Lifecycle(err)
	}

	logFile, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, constants.LogFileMode)
	if err != nil {
		return errs.Lifecycle(err)
	}
	defer logFile.Close()

	exe, err := os.Executable()
	if err != nil {
		return errs.Lifecycle(err)
	}

	cmd := exec.Command(exe, constants.CommandServe, "-"+constants.FlagHTTP)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return errs.Lifecycle(err)
	}

	if err := os.WriteFile(cfg.PIDFile, []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), constants.PIDFileMode); err != nil {
		_ = cmd.Process.Kill()
		return errs.Lifecycle(err)
	}

	deadline := time.Now().Add(constants.StartTimeout)
	for time.Now().Before(deadline) {
		if !processAlive(cmd.Process.Pid) {
			_ = os.Remove(cfg.PIDFile)
			return errs.ErrLifecycle
		}
		conn, err := net.DialTimeout("tcp", cfg.HTTPAddr(), constants.StartPollPeriod)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(constants.StartPollPeriod)
	}

	_ = Stop(cfg)
	return errs.ErrLifecycle
}

func Stop(cfg config.Config) error {
	pid, running, err := readRunningPID(cfg.PIDFile)
	if err != nil {
		return err
	}
	if !running {
		_ = os.Remove(cfg.PIDFile)
		return errs.ErrNotRunning
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return errs.Lifecycle(err)
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return errs.Lifecycle(err)
	}

	deadline := time.Now().Add(constants.StopWaitTimeout)
	for time.Now().Before(deadline) {
		if !processAlive(pid) {
			_ = os.Remove(cfg.PIDFile)
			return nil
		}
		time.Sleep(constants.StopPollPeriod)
	}

	_ = proc.Kill()
	_ = os.Remove(cfg.PIDFile)
	return nil
}

func readRunningPID(path string) (int, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, nil
		}
		return 0, false, errs.Lifecycle(err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, false, errs.Lifecycle(err)
	}
	return pid, processAlive(pid), nil
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return proc.Signal(syscall.Signal(0)) == nil
}
