//go:build linux

package unix

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/mengzhuo/govt/pty"
)

// Config describes a Unix PTY child process.
type Config struct {
	Command string
	Args    []string
	Env     []string
	Dir     string
	Cols    int
	Rows    int
}

// PTY is a Linux pseudo-terminal transport.
type PTY struct {
	mu       sync.Mutex
	master   *os.File
	cmd      *exec.Cmd
	done     chan struct{}
	exitCode int
	waitErr  error
	once     sync.Once
}

// Open starts an interactive shell in a PTY.
func Open() (pty.Transport, error) {
	return Start(Config{})
}

// Start creates a PTY and starts Config.Command. Empty Command uses $SHELL or
// /bin/sh.
func Start(cfg Config) (pty.Transport, error) {
	cols, rows := cfg.Cols, cfg.Rows
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 24
	}
	if cols > 32767 {
		cols = 32767
	}
	if rows > 32767 {
		rows = 32767
	}

	master, slave, err := openPTY()
	if err != nil {
		return nil, err
	}
	if err := resizeFD(slave.Fd(), cols, rows); err != nil {
		_ = master.Close()
		_ = slave.Close()
		return nil, fmt.Errorf("pty: set size: %w", err)
	}
	if err := makeRaw(slave.Fd()); err != nil {
		_ = master.Close()
		_ = slave.Close()
		return nil, fmt.Errorf("pty: raw mode: %w", err)
	}

	cmdName := cfg.Command
	if cmdName == "" {
		cmdName = os.Getenv("SHELL")
		if cmdName == "" {
			cmdName = "/bin/sh"
		}
	}
	cmd := exec.Command(cmdName, cfg.Args...)
	cmd.Env = cfg.Env
	cmd.Dir = cfg.Dir
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		_ = master.Close()
		_ = slave.Close()
		return nil, fmt.Errorf("pty: start %q: %w", cmdName, err)
	}
	_ = slave.Close()

	p := &PTY{master: master, cmd: cmd, done: make(chan struct{})}
	go p.wait()
	return p, nil
}

// Read reads child output.
func (p *PTY) Read(b []byte) (int, error) {
	f := p.file()
	if f == nil {
		return 0, os.ErrClosed
	}
	return f.Read(b)
}

// Write writes child input.
func (p *PTY) Write(b []byte) (int, error) {
	f := p.file()
	if f == nil {
		return 0, os.ErrClosed
	}
	return f.Write(b)
}

// Resize changes the terminal size.
func (p *PTY) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 || cols > 32767 || rows > 32767 {
		return fmt.Errorf("pty: invalid size %dx%d", cols, rows)
	}
	f := p.file()
	if f == nil {
		return os.ErrClosed
	}
	return resizeFD(f.Fd(), cols, rows)
}

// Wait returns the child exit code.
func (p *PTY) Wait() (int, error) {
	if p == nil {
		return 0, os.ErrClosed
	}
	<-p.done
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.exitCode, p.waitErr
}

// Close hangs up the child, gives it a short grace period, then kills it.
func (p *PTY) Close() error {
	if p == nil {
		return nil
	}
	p.once.Do(func() {
		p.mu.Lock()
		cmd := p.cmd
		master := p.master
		p.master = nil
		p.mu.Unlock()

		if cmd != nil && cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGHUP)
			select {
			case <-p.done:
			case <-time.After(500 * time.Millisecond):
				_ = cmd.Process.Kill()
				<-p.done
			}
		}
		if master != nil {
			_ = master.Close()
		}
	})
	return nil
}

func (p *PTY) file() *os.File {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.master
}

func (p *PTY) wait() {
	err := p.cmd.Wait()
	code, waitErr := exitCode(err)
	p.mu.Lock()
	p.exitCode, p.waitErr = code, waitErr
	p.mu.Unlock()
	close(p.done)
}

func exitCode(err error) (int, error) {
	if err == nil {
		return 0, nil
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		return -1, err
	}
	if ws, ok := ee.Sys().(syscall.WaitStatus); ok {
		if ws.Signaled() {
			return 128 + int(ws.Signal()), nil
		}
		return ws.ExitStatus(), nil
	}
	return ee.ExitCode(), nil
}

func openPTY() (*os.File, *os.File, error) {
	fd, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("pty: open /dev/ptmx: %w", err)
	}
	master := os.NewFile(uintptr(fd), "pty-master")
	var unlock int32
	if err := ioctl(uintptr(fd), syscall.TIOCSPTLCK, unsafe.Pointer(&unlock)); err != nil {
		_ = master.Close()
		return nil, nil, fmt.Errorf("pty: unlock: %w", err)
	}
	var n uint32
	if err := ioctl(uintptr(fd), syscall.TIOCGPTN, unsafe.Pointer(&n)); err != nil {
		_ = master.Close()
		return nil, nil, fmt.Errorf("pty: get number: %w", err)
	}
	slavePath := fmt.Sprintf("/dev/pts/%d", n)
	sfd, err := syscall.Open(slavePath, syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		_ = master.Close()
		return nil, nil, fmt.Errorf("pty: open %s: %w", slavePath, err)
	}
	return master, os.NewFile(uintptr(sfd), "pty-slave"), nil
}

func ioctl(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func resizeFD(fd uintptr, cols, rows int) error {
	ws := struct {
		Row, Col, Xpixel, Ypixel uint16
	}{Row: uint16(rows), Col: uint16(cols)}
	return ioctl(fd, syscall.TIOCSWINSZ, unsafe.Pointer(&ws))
}

func makeRaw(fd uintptr) error {
	var t syscall.Termios
	if err := ioctl(fd, syscall.TCGETS, unsafe.Pointer(&t)); err != nil {
		return err
	}
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB
	t.Cflag |= syscall.CS8
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	return ioctl(fd, syscall.TCSETS, unsafe.Pointer(&t))
}

var _ pty.Transport = (*PTY)(nil)
