package goxr_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/echocat/goxr"
	"github.com/echocat/goxr/box/packed"
	"github.com/stretchr/testify/require"
)

func checkResource(t *testing.T, box goxr.Box, name, want string) {
	t.Helper()
	info, err := box.Info(name)
	require.NoError(t, err)
	require.Equal(t, int64(len(want)), info.Size())
	f, err := box.Open(name)
	require.NoError(t, err)
	defer f.Close()
	data, err := io.ReadAll(f)
	require.NoError(t, err)
	require.Equal(t, want, string(data))
}

func TestOpenBoxByFallsBackToBasesInOrder(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(first, "index.html"), []byte("override"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(second, "index.html"), []byte("default"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(second, "theme.css"), []byte("css"), 0644))

	candidate := filepath.Join(t.TempDir(), "app")
	require.NoError(t, os.WriteFile(candidate, []byte("unpacked executable"), 0644))
	box, err := goxr.OpenBoxBy(candidate, first, second)
	require.NoError(t, err)
	defer box.Close()
	checkResource(t, box, "index.html", "override")
	checkResource(t, box, "theme.css", "css")
	_, err = box.Open("missing.txt")
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = box.Info("missing.txt")
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestOpenBoxByPrefersPackedResources(t *testing.T) {
	base := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(base, "index.html"), []byte("local"), 0644))
	archive := filepath.Join(t.TempDir(), "bundle")
	w, err := packed.NewWriter(archive, packed.OpenModeCreateOnly, packed.WriteModeNewOnly)
	require.NoError(t, err)
	for _, resource := range []struct{ name, content string }{
		{"index.html", "packed"}, {"assets/icon.bin", "\x00\xff\x01"},
	} {
		if err := w.Write(packed.TargetEntry{Filename: resource.name}, strings.NewReader(resource.content)); err != nil {
			w.Close()
			t.Fatal(err)
		}
	}
	require.NoError(t, w.Close())

	box, err := goxr.OpenBoxBy(archive, base)
	require.NoError(t, err)
	defer box.Close()
	checkResource(t, box, "index.html", "packed")
	checkResource(t, box, "assets/icon.bin", "\x00\xff\x01")
}
