package app

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unsafe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

const (
	restartPIDEnv      = "GAME_RADAR_RESTART_PID"
	restartWaitTimeout = 10 * time.Second
	webviewProcessName = "msedgewebview2.exe"
)

// IsRestartRequired reports whether a saved setting differs from the one this process started with.
func (a *App) IsRestartRequired() bool {
	return a.config.getSoftwareRendering() != a.startedSoftwareRendering
}

// RestartApp closes the app; RelaunchIfRequested then starts it again.
func (a *App) RestartApp() error {
	if _, err := os.Executable(); err != nil {
		return fmt.Errorf("app.RestartApp: %w", err)
	}
	a.logger.InfoContext(a.ctx, "restart requested")
	a.restartRequested.Store(true)
	wailsRuntime.Quit(a.ctx)
	return nil
}

// RelaunchIfRequested starts a new copy of the app if the user asked for a restart. Call it on shutdown.
func (a *App) RelaunchIfRequested() {
	if !a.restartRequested.Load() {
		return
	}
	if err := relaunch(); err != nil {
		a.logger.Error("restart failed", "error", err)
		return
	}
	a.logger.Info("new app process started")
}

func relaunch() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), restartPIDEnv+"="+strconv.Itoa(os.Getpid()))
	if err = cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// WaitForPreviousInstance blocks until the process that restarted the app and its WebView2 browser are gone.
// WebView2 refuses to start with other GPU options while the old browser still uses the same data folder,
// and the app finds its own window by title, so two copies must not overlap.
func WaitForPreviousInstance() {
	value := os.Getenv(restartPIDEnv)
	if value == "" {
		return
	}
	_ = os.Unsetenv(restartPIDEnv)
	pid, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return
	}

	handles := openPreviousProcesses(uint32(pid))
	deadline := time.Now().Add(restartWaitTimeout)
	for _, handle := range handles {
		left := max(time.Until(deadline), 0)
		_, _ = windows.WaitForSingleObject(handle, uint32(left.Milliseconds()))
		_ = windows.CloseHandle(handle)
	}
}

func openPreviousProcesses(pid uint32) []windows.Handle {
	var handles []windows.Handle
	open := func(id uint32) {
		// An error means that the process is already gone.
		if handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, id); err == nil {
			handles = append(handles, handle)
		}
	}
	open(pid)

	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return handles
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()

	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if entry.ParentProcessID == pid && strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), webviewProcessName) {
			open(entry.ProcessID)
		}
	}
	return handles
}
