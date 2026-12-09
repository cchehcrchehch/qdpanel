package termx

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"
)

const (
	ioctlTIOCSPTLCK = 0x40045431
	ioctlTIOCGPTN   = 0x80045430
	ioctlTIOCSWINSZ = 0x5414
)

type winsize struct {
	Rows uint16
	Cols uint16
	X    uint16
	Y    uint16
}

type Session struct {
	cmd  *exec.Cmd
	ptmx *os.File
	once sync.Once
}

func Start(shell string) (*Session, error) {
	if shell == "" {
		shell = "/bin/sh"
	}
	ptmx, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return startPipe(shell)
	}
	var unlock int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, ptmx.Fd(), ioctlTIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		ptmx.Close()
		return startPipe(shell)
	}
	var ptyNum uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, ptmx.Fd(), ioctlTIOCGPTN, uintptr(unsafe.Pointer(&ptyNum))); errno != 0 {
		ptmx.Close()
		return startPipe(shell)
	}
	slave, err := os.OpenFile(ptsName(ptyNum), os.O_RDWR, 0)
	if err != nil {
		ptmx.Close()
		return startPipe(shell)
	}

	cmd := exec.Command(shell)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		slave.Close()
		ptmx.Close()
		return nil, err
	}
	slave.Close()
	return &Session{cmd: cmd, ptmx: ptmx}, nil
}

func startPipe(shell string) (*Session, error) {
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(shell, "-i")
	cmd.Stdin = pr
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		return nil, err
	}
	return &Session{cmd: cmd, ptmx: pw}, nil
}

func ptsName(n uint32) string {
	return fmt.Sprintf("/dev/pts/%d", n)
}

func (s *Session) Read(p []byte) (int, error) {
	return s.ptmx.Read(p)
}

func (s *Session) Write(p []byte) (int, error) {
	return s.ptmx.Write(p)
}

func (s *Session) Resize(cols, rows uint16) error {
	if s.cmd == nil {
		return errors.New("session closed")
	}
	ws := winsize{Rows: rows, Cols: cols}
	var fd uintptr
	if s.cmd.Process != nil {
		fd = s.ptmx.Fd()
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlTIOCSWINSZ, uintptr(unsafe.Pointer(&ws)))
	if errno != 0 {
		return errno
	}
	return nil
}

func (s *Session) Wait() error {
	if s.cmd == nil {
		return nil
	}
	return s.cmd.Wait()
}

func (s *Session) Close() error {
	var err error
	s.once.Do(func() {
		if s.cmd != nil && s.cmd.Process != nil {
			s.cmd.Process.Kill()
		}
		if s.ptmx != nil {
			err = s.ptmx.Close()
		}
	})
	return err
}

var _ io.ReadWriteCloser = (*Session)(nil)
