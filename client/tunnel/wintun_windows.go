package tunnel

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const wintunVersion = "0.14.1"
const wintunDownloadURL = "https://www.wintun.net/builds/wintun-" + wintunVersion + ".zip"

func ensureWintun() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}
	dllPath := filepath.Join(filepath.Dir(exePath), "wintun.dll")

	if _, err := os.Stat(dllPath); err == nil {
		return nil
	}

	fmt.Printf("[isoguard] wintun.dll not found, downloading v%s ...\n", wintunVersion)

	resp, err := http.Get(wintunDownloadURL)
	if err != nil {
		return fmt.Errorf("download wintun: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download wintun: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read wintun archive: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return fmt.Errorf("open wintun archive: %w", err)
	}

	arch := runtime.GOARCH
	if arch == "386" {
		arch = "x86"
	}
	target := fmt.Sprintf("wintun/bin/%s/wintun.dll", arch)

	for _, f := range zr.File {
		if f.Name != target {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("extract wintun.dll: %w", err)
		}
		defer rc.Close()

		out, err := os.Create(dllPath)
		if err != nil {
			return fmt.Errorf("create wintun.dll: %w", err)
		}

		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			os.Remove(dllPath)
			return fmt.Errorf("write wintun.dll: %w", err)
		}
		out.Close()

		fmt.Printf("[isoguard] wintun.dll v%s installed (%s)\n", wintunVersion, dllPath)
		return nil
	}

	return fmt.Errorf("wintun.dll for arch %q not found in archive", runtime.GOARCH)
}
