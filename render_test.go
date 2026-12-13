package solidcraft

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

func TestRenderRejectsBadInput(t *testing.T) {
	box := design.NewDesign().SolidBox(solid.Box{
		Length: MM(10),
		Width:  MM(10),
		Height: MM(10),
	})

	if err := Render(nil, "part.png", nil); err == nil {
		t.Fatal("nil design: expected an error")
	}
	if err := Render(box, "", nil); err == nil {
		t.Fatal("empty path: expected an error")
	}
	if err := Render(box, "part.jpg", nil); err == nil {
		t.Fatal("non-png path: expected an error")
	}
	if err := Render(box, "part.png", &RenderOptions{Width: -1}); err == nil {
		t.Fatal("negative width: expected an error")
	}
	if err := Render(box, "part.png", &RenderOptions{Timeout: -time.Second}); err == nil {
		t.Fatal("negative timeout: expected an error")
	}
}

func TestRenderWritesPNG(t *testing.T) {
	if _, err := exec.LookPath("solidcraft-cli"); err != nil {
		t.Skip("solidcraft-cli not on PATH")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "box.png")
	box := design.NewDesign().SolidBox(solid.Box{
		Name:     "Cube",
		BodyName: "Cube",
		Length:   MM(20),
		Width:    MM(10),
		Height:   MM(8),
	})
	opts := &RenderOptions{Width: 64, Height: 48}

	if err := Render(box, out, opts); err != nil {
		t.Fatal(err)
	}
	assertPNGSize(t, out, 64, 48)

	// A second call replaces the file.
	if err := Render(box, out, opts); err != nil {
		t.Fatal(err)
	}
	assertPNGSize(t, out, 64, 48)
}

func assertPNGSize(t *testing.T, path string, width, height int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != width || cfg.Height != height {
		t.Fatalf("png size: got %d x %d, want %d x %d", cfg.Width, cfg.Height, width, height)
	}
}
