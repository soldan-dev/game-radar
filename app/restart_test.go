package app

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

const testRoleEnv = "GAME_RADAR_TEST_ROLE"

func TestMain(m *testing.M) {
	switch os.Getenv(testRoleEnv) {
	case "browser":
		time.Sleep(3 * time.Second)
		os.Exit(0)
	case "old":
		// Leaves a "browser" child behind and exits before it, as the app does.
		cmd := exec.Command(os.Getenv("GAME_RADAR_TEST_BROWSER"))
		cmd.Env = append(os.Environ(), testRoleEnv+"=browser")
		if cmd.Start() != nil {
			os.Exit(1)
		}
		time.Sleep(time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestWaitForPreviousInstance(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	browser := filepath.Join(t.TempDir(), webviewProcessName)
	src, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	dst, err := os.Create(browser)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(dst, src); err != nil {
		t.Fatal(err)
	}
	if err = dst.Close(); err != nil {
		t.Fatal(err)
	}

	old := exec.Command(exe)
	old.Env = append(os.Environ(), testRoleEnv+"=old", "GAME_RADAR_TEST_BROWSER="+browser)
	start := time.Now()
	if err = old.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)

	t.Setenv(restartPIDEnv, strconv.Itoa(old.Process.Pid))
	WaitForPreviousInstance()
	if waited := time.Since(start); waited < 2500*time.Millisecond || waited > 9*time.Second {
		t.Fatalf("returned after %v, want to wait for the browser process", waited)
	}
	if os.Getenv(restartPIDEnv) != "" {
		t.Fatal("restart variable must not be inherited by later processes")
	}
	_ = old.Wait()

	start = time.Now()
	WaitForPreviousInstance()
	if time.Since(start) > time.Second {
		t.Fatal("a normal start must not wait")
	}
}
