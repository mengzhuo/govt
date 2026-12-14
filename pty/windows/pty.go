//go:build windows

package windows

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/mengzhuo/govt/pty"
)

// Config describes a ConPTY child process.
type Config struct {
	Command string
	Args    []string
	Env     []string
	Dir     string
	Cols    int
	Rows    int
}

// PTY is a ConPTY transport.
type PTY struct {
	in  *os.File
	out *os.File

	waitDone chan struct{}
	process  syscall.Handle
	pc       uintptr
	mu       sync.Mutex // guards in and out
	pcMu     sync.Mutex // serializes pseudo console close and resize
	once     sync.Once
	exitCode int
	waitErr  error
}

const (
	extendedStartupInfoPresent  = 0x00080000
	procThreadAttrPseudoConsole = 0x00020016
	closeGrace                  = 500 * time.Millisecond
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procCreatePseudoConsole = kernel32.NewProc("CreatePseudoConsole")
	procResizePseudoConsole = kernel32.NewProc("ResizePseudoConsole")
	procClosePseudoConsole  = kernel32.NewProc("ClosePseudoConsole")
	procInitializeAttrList  = kernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateAttr          = kernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteAttrList      = kernel32.NewProc("DeleteProcThreadAttributeList")
	procTerminateProcess    = kernel32.NewProc("TerminateProcess")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	procGetExitCodeProcess  = kernel32.NewProc("GetExitCodeProcess")
)

type startupInfoEx struct {
	StartupInfo   syscall.StartupInfo
	AttributeList unsafe.Pointer
}

// Open starts an interactive shell in a ConPTY.
func Open() (pty.Transport, error) {
	return Start(Config{})
}

// Start creates a ConPTY and starts Config.Command. Empty Command uses
// %COMSPEC% (usually cmd.exe). Default size is 80x24.
func Start(cfg Config) (pty.Transport, error) {
	for _, proc := range []*syscall.LazyProc{
		procCreatePseudoConsole, procResizePseudoConsole, procClosePseudoConsole,
		procInitializeAttrList, procUpdateAttr, procDeleteAttrList, procTerminateProcess,
		procWaitForSingleObject, procGetExitCodeProcess,
	} {
		if err := proc.Find(); err != nil {
			return nil, pty.ErrUnsupported
		}
	}

	cols, rows := cfg.Cols, cfg.Rows
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 24
	}
	size := coord(cols, rows)

	var inRead, inWrite, outRead, outWrite syscall.Handle
	if err := syscall.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, fmt.Errorf("conpty: input pipe: %w", err)
	}
	if err := syscall.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		syscall.CloseHandle(inRead)
		syscall.CloseHandle(inWrite)
		return nil, fmt.Errorf("conpty: output pipe: %w", err)
	}

	var pc uintptr
	hr, _, _ := procCreatePseudoConsole.Call(
		uintptr(size), uintptr(inRead), uintptr(outWrite), 0,
		uintptr(unsafe.Pointer(&pc)),
	)
	if int32(hr) < 0 {
		syscall.CloseHandle(inRead)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		syscall.CloseHandle(outWrite)
		return nil, hresultErr("CreatePseudoConsole", hr)
	}
	syscall.CloseHandle(inRead)
	syscall.CloseHandle(outWrite)

	cmd := cfg.Command
	if cmd == "" {
		cmd = os.Getenv("COMSPEC")
		if cmd == "" {
			cmd = "cmd.exe"
		}
	}
	resolved, err := exec.LookPath(cmd)
	if err != nil {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("conpty: resolve %q: %w", cmd, err)
	}
	cmdline := syscall.EscapeArg(resolved)
	for _, arg := range cfg.Args {
		cmdline += " " + syscall.EscapeArg(arg)
	}
	cmdlinep, err := syscall.UTF16PtrFromString(cmdline)
	if err != nil {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, err
	}

	var dirp *uint16
	if cfg.Dir != "" {
		dirp, err = syscall.UTF16PtrFromString(cfg.Dir)
		if err != nil {
			closePC(pc)
			syscall.CloseHandle(inWrite)
			syscall.CloseHandle(outRead)
			return nil, err
		}
	}

	attrSize := uintptr(0)
	procInitializeAttrList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attrSize)))
	if attrSize == 0 {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("conpty: InitializeProcThreadAttributeList")
	}
	attrBuf := make([]byte, attrSize)
	attrList := unsafe.Pointer(&attrBuf[0])
	ok, _, e := procInitializeAttrList.Call(uintptr(attrList), 1, 0, uintptr(unsafe.Pointer(&attrSize)))
	if ok == 0 {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("conpty: attribute list: %w", e)
	}
	defer runtime.KeepAlive(attrBuf)
	defer procDeleteAttrList.Call(uintptr(attrList))

	ok, _, e = procUpdateAttr.Call(
		uintptr(attrList), 0,
		procThreadAttrPseudoConsole,
		pc, unsafe.Sizeof(pc), 0, 0,
	)
	if ok == 0 {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("conpty: UpdateProcThreadAttribute: %w", e)
	}

	si := startupInfoEx{}
	si.StartupInfo.Cb = uint32(unsafe.Sizeof(si))
	si.StartupInfo.Flags = syscall.STARTF_USESTDHANDLES
	si.StartupInfo.StdInput = syscall.InvalidHandle
	si.StartupInfo.StdOutput = syscall.InvalidHandle
	si.StartupInfo.StdErr = syscall.InvalidHandle
	si.AttributeList = attrList
	var pi syscall.ProcessInformation
	env := cfg.Env
	if env == nil {
		env = os.Environ()
	}
	envp := makeEnv(env)
	flags := uint32(extendedStartupInfoPresent | syscall.CREATE_UNICODE_ENVIRONMENT)
	appPtr, err := syscall.UTF16PtrFromString(resolved)
	if err != nil {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, err
	}
	if err := syscall.CreateProcess(appPtr, cmdlinep, nil, nil, false, flags, envp, dirp, &si.StartupInfo, &pi); err != nil {
		closePC(pc)
		syscall.CloseHandle(inWrite)
		syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("conpty: CreateProcess: %w", err)
	}
	runtime.KeepAlive(attrBuf)
	runtime.KeepAlive(envp)
	syscall.CloseHandle(pi.Thread)

	p := &PTY{
		in:       os.NewFile(uintptr(inWrite), "conpty-in"),
		out:      os.NewFile(uintptr(outRead), "conpty-out"),
		waitDone: make(chan struct{}),
		pc:       pc,
		process:  pi.Process,
	}
	go p.waitWorker()
	if p.in == nil || p.out == nil {
		p.Close()
		return nil, fmt.Errorf("conpty: invalid pipe handle")
	}
	return p, nil
}

// Read reads child output.
func (p *PTY) Read(b []byte) (int, error) {
	if p == nil {
		return 0, os.ErrClosed
	}
	p.mu.Lock()
	f := p.out
	p.mu.Unlock()
	if f == nil {
		return 0, os.ErrClosed
	}
	return f.Read(b)
}

// Write writes child input.
func (p *PTY) Write(b []byte) (int, error) {
	if p == nil {
		return 0, os.ErrClosed
	}
	p.mu.Lock()
	f := p.in
	p.mu.Unlock()
	if f == nil {
		return 0, os.ErrClosed
	}
	return f.Write(b)
}

// Resize changes the pseudo console size.
func (p *PTY) Resize(cols, rows int) error {
	if p == nil {
		return os.ErrClosed
	}
	if cols <= 0 || rows <= 0 || cols > 32767 || rows > 32767 {
		return fmt.Errorf("conpty: invalid size %dx%d", cols, rows)
	}
	p.pcMu.Lock()
	pc := p.pc
	if pc == 0 {
		p.pcMu.Unlock()
		return os.ErrClosed
	}
	hr, _, _ := procResizePseudoConsole.Call(pc, uintptr(coord(cols, rows)))
	p.pcMu.Unlock()
	if int32(hr) < 0 {
		return hresultErr("ResizePseudoConsole", hr)
	}
	return nil
}

// Wait returns the child exit code. It is safe to call after Close and from
// multiple goroutines.
func (p *PTY) Wait() (int, error) {
	if p == nil || p.waitDone == nil {
		return 0, os.ErrClosed
	}
	<-p.waitDone
	return p.exitCode, p.waitErr
}

func (p *PTY) waitWorker() {
	r, _, err := procWaitForSingleObject.Call(uintptr(p.process), 0xffffffff)
	if r != 0 {
		p.waitErr = fmt.Errorf("conpty: WaitForSingleObject: %w", err)
	} else if code, err := exitCodeOf(p.process); err != nil {
		p.waitErr = err
	} else {
		p.exitCode = code
	}
	close(p.waitDone)
}

// Close closes the pseudo console, gives the child a short grace period,
// then terminates it if necessary. The exit code remains available through
// Wait.
func (p *PTY) Close() error {
	if p == nil {
		return nil
	}
	p.once.Do(func() {
		p.mu.Lock()
		in, out := p.in, p.out
		p.in, p.out = nil, nil
		p.mu.Unlock()
		if in != nil {
			_ = in.Close()
		}

		p.pcMu.Lock()
		if p.pc != 0 {
			procClosePseudoConsole.Call(p.pc)
			p.pc = 0
		}
		p.pcMu.Unlock()

		if p.waitDone != nil {
			select {
			case <-p.waitDone:
			case <-time.After(closeGrace):
				if p.process != 0 {
					procTerminateProcess.Call(uintptr(p.process), 1)
				}
				<-p.waitDone
			}
		}
		if out != nil {
			_ = out.Close()
		}
		if p.process != 0 {
			syscall.CloseHandle(p.process)
			p.process = 0
		}
	})
	return nil
}

func exitCodeOf(proc syscall.Handle) (int, error) {
	var code uint32
	ok, _, err := procGetExitCodeProcess.Call(uintptr(proc), uintptr(unsafe.Pointer(&code)))
	if ok == 0 {
		return 0, fmt.Errorf("conpty: GetExitCodeProcess: %w", err)
	}
	return int(code), nil
}

func coord(cols, rows int) uint32 {
	return uint32(uint16(cols)) | uint32(uint16(rows))<<16
}

func closePC(pc uintptr) {
	if pc != 0 {
		procClosePseudoConsole.Call(pc)
	}
}

func hresultErr(op string, hr uintptr) error {
	return fmt.Errorf("conpty: %s failed (HRESULT 0x%08x)", op, uint32(hr))
}

func makeEnv(env []string) *uint16 {
	var out []uint16
	for _, e := range env {
		out = append(out, syscall.StringToUTF16(e)...)
	}
	out = append(out, 0)
	return &out[0]
}

var _ pty.Transport = (*PTY)(nil)
