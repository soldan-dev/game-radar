package app

import (
	"os"
	"testing"
)

func TestSoftwareRenderingConfig(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	load := func(want bool, when string) *Config {
		t.Helper()
		c, err := LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if got := c.getSoftwareRendering(); got != want {
			t.Fatalf("%s: software rendering = %v, want %v", when, got, want)
		}
		return c
	}

	load(true, "no config file")

	if err = os.WriteFile(configFile, []byte("language = \"en\"\n[radar]\n  amplifier = 1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := load(true, "older file without the setting")

	if err = c.setSoftwareRendering(false); err != nil {
		t.Fatal(err)
	}
	c = load(false, "after switching off")

	if err = c.setSoftwareRendering(true); err != nil {
		t.Fatal(err)
	}
	load(true, "after switching on")
}
