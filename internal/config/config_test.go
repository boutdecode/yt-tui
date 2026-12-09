package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureRemovesBadPlayerClient(t *testing.T) {
	dir := t.TempDir()
	c := Config{MusicDir: filepath.Join(dir, "m"), ConfigDir: dir, CacheDir: dir}
	old := "# x\n" + badPlayerClient + "\n--js-runtimes node\n# " + badPlayerClient + "\n"
	if err := os.WriteFile(c.YtDlpConfPath(), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.Ensure(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(c.YtDlpConfPath())
	if want := "# x\n--js-runtimes node\n# " + badPlayerClient + "\n"; string(got) != want {
		t.Fatalf("conf = %q, attendu %q", got, want)
	}
	if bak, _ := os.ReadFile(c.YtDlpConfPath() + ".bak"); string(bak) != old {
		t.Fatalf("sauvegarde incorrecte : %q", bak)
	}
}

func TestEnsureKeepsCleanConf(t *testing.T) {
	dir := t.TempDir()
	c := Config{MusicDir: filepath.Join(dir, "m"), ConfigDir: dir, CacheDir: dir}
	if err := c.Ensure(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(c.YtDlpConfPath())
	if strings.Contains(string(got), "player_client") {
		t.Fatalf("la conf par défaut contient player_client : %q", got)
	}
	if err := c.Ensure(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.YtDlpConfPath() + ".bak"); err == nil {
		t.Fatal("sauvegarde inattendue pour une conf saine")
	}
}
