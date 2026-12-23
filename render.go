package solidcraft

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/paulvollmer/solidcraft-go/design"
)

// RenderOptions controls the PNG written by Render.
// A nil options value uses the CLI defaults: 1024 by 768 pixels and an opaque background.
type RenderOptions struct {
	// Width and Height are the image size in pixels.
	// Zero leaves that side to solidcraft-cli.
	Width  int
	Height int
	// Transparent writes a straight-alpha background.
	Transparent bool
	// Timeout stops the render after this duration, rounded up to whole seconds.
	// Zero means no limit.
	Timeout time.Duration
}

// Render writes a PNG of d by running solidcraft-cli render.
// outPath must end in .png. An existing file at that path is replaced.
func Render(d *design.Design, outPath string, opts *RenderOptions) error {
	if d == nil {
		return fmt.Errorf("solidcraft: render: design is nil")
	}
	if outPath == "" {
		return fmt.Errorf("solidcraft: render: png path is empty")
	}
	if !strings.EqualFold(filepath.Ext(outPath), ".png") {
		return fmt.Errorf("solidcraft: render: %s must end in .png", outPath)
	}
	if opts == nil {
		opts = &RenderOptions{}
	}
	if opts.Width < 0 || opts.Height < 0 {
		return fmt.Errorf("solidcraft: render: width and height must be >= 0")
	}
	if opts.Timeout < 0 {
		return fmt.Errorf("solidcraft: render: timeout must be >= 0")
	}

	data, err := d.JSON()
	if err != nil {
		return fmt.Errorf("solidcraft: render: marshal script: %w", err)
	}

	tmp, err := os.CreateTemp("", "sc-render-*.json")
	if err != nil {
		return fmt.Errorf("solidcraft: render: create temp script: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("solidcraft: render: write temp script: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("solidcraft: render: close temp script: %w", err)
	}

	args := []string{"render", tmpPath, "--out", outPath, "--overwrite"}
	if opts.Width > 0 {
		args = append(args, "--width", strconv.Itoa(opts.Width))
	}
	if opts.Height > 0 {
		args = append(args, "--height", strconv.Itoa(opts.Height))
	}
	if opts.Transparent {
		args = append(args, "--transparent")
	}
	if opts.Timeout > 0 {
		secs := int((opts.Timeout + time.Second - 1) / time.Second)
		args = append(args, "--timeout", strconv.Itoa(secs))
	}

	cmd := exec.Command("solidcraft-cli", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return fmt.Errorf("solidcraft: render: solidcraft-cli failed: %w", err)
		}
		return fmt.Errorf("solidcraft: render: solidcraft-cli failed: %w\n%s", err, msg)
	}
	return nil
}

// MustRender is like Render but panics on any error, including input validation and solidcraft-cli failure.
func MustRender(d *design.Design, outPath string, opts *RenderOptions) {
	err := Render(d, outPath, opts)
	if err != nil {
		panic(err)
	}
}
