package devices

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

//go:embed disks.ps1
var diskQuery string

func ListDisk() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", diskQuery)
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("Windows disk query: %w", ctx.Err())
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("query Windows disks (check CIM access): %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return fmt.Errorf("start Windows PowerShell: %w", err)
	}
	return printDisks(os.Stdout, data)
}

type disk struct {
	Index        int
	Manufacturer string
	Model        string
	Size         *uint64
	Volumes      []struct {
		Size      uint64
		FreeSpace uint64
	}
}

func field(value string) string {
	if value = strings.Join(strings.Fields(value), " "); value == "" {
		return "N/A"
	}
	return value
}

func printDisks(w io.Writer, data []byte) error {
	var disks []disk
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &disks); err != nil {
		return fmt.Errorf("decode Windows disk information: %w", err)
	}
	if len(disks) == 0 {
		return errors.New("no disks reported by Windows")
	}
	for _, d := range disks {
		size, percent, remaining := "N/A", "N/A", "N/A"
		if d.Size != nil {
			size = fmt.Sprintf("%d GB", *d.Size>>30)
		}
		var total, free uint64
		for _, v := range d.Volumes {
			total += v.Size
			free += v.FreeSpace
		}
		if total > 0 {
			percent = fmt.Sprintf("%d%%", int(100*float64(free)/float64(total)))
			remaining = fmt.Sprint(free)
		}
		fmt.Fprintln(w, "┌────────────────────────────")
		fmt.Fprintf(w, "│ Name:             Disk %d\n", d.Index)
		fmt.Fprintf(w, "│ Vendor:           %s\n", field(d.Manufacturer))
		fmt.Fprintf(w, "│ Model:            %s\n", field(d.Model))
		fmt.Fprintf(w, "│ Size:             %s\n", size)
		fmt.Fprintf(w, "│ Remaining:        %s\n", percent)
		fmt.Fprintf(w, "│ Remaining bytes:  %s\n", remaining)
		fmt.Fprintln(w, "└────────────────────────────")
		fmt.Fprintln(w)
	}
	return nil
}
