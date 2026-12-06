package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const arrkGitHubAPI = "https://api.github.com/repos/aarontully/arrk"

type arrkRelease struct {
	TagName string `json:"tag_name"`
}

func updateArrk(requestedVersion string) error {
	version := strings.TrimSpace(requestedVersion)
	var err error
	if version == "" {
		version, err = latestArrkVersion()
		if err != nil {
			return err
		}
	}
	if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`).MatchString(version) {
		return errors.New("version must be a release tag such as v1.2.3 or v1.2.3-beta.1")
	}
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	asset, err := arrkReleaseAsset(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	baseURL := "https://github.com/aarontully/arrk/releases/download/" + version + "/"
	archive, err := downloadReleaseFile(baseURL + asset)
	if err != nil {
		return fmt.Errorf("could not download arrk %s for %s/%s: %w", version, runtime.GOOS, runtime.GOARCH, err)
	}
	checksums, err := downloadReleaseFile(baseURL + "checksums.txt")
	if err != nil {
		return fmt.Errorf("could not download checksums for arrk %s: %w", version, err)
	}
	if err := verifyArrkChecksum(asset, archive, checksums); err != nil {
		return err
	}
	binary, err := extractArrkBinary(asset, archive)
	if err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not locate the running arrk executable: %w", err)
	}
	if resolved, resolveErr := filepath.EvalSymlinks(executable); resolveErr == nil {
		executable = resolved
	}
	if err := installUpdatedBinary(executable, binary); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		fmt.Printf("Arrk %s is staged and will replace this executable after arrk exits.\n", version)
	} else {
		fmt.Printf("Updated arrk to %s at %s.\n", version, executable)
	}
	return nil
}

func latestArrkVersion() (string, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	request, _ := http.NewRequest(http.MethodGet, arrkGitHubAPI+"/releases/latest", nil)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "arrk-updater")
	response, err := client.Do(request)
	if err == nil && response.StatusCode == http.StatusOK {
		defer response.Body.Close()
		var release arrkRelease
		if err := json.NewDecoder(response.Body).Decode(&release); err != nil {
			return "", fmt.Errorf("could not read latest arrk release: %w", err)
		}
		if release.TagName == "" {
			return "", errors.New("GitHub returned a release without a version tag")
		}
		return release.TagName, nil
	}
	if response != nil {
		response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			return "", fmt.Errorf("could not find the latest stable arrk release: GitHub returned %s", response.Status)
		}
	} else if err != nil {
		return "", fmt.Errorf("could not contact GitHub for the latest arrk release: %w", err)
	}

	request, _ = http.NewRequest(http.MethodGet, arrkGitHubAPI+"/releases?per_page=1", nil)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "arrk-updater")
	response, err = client.Do(request)
	if err != nil {
		return "", fmt.Errorf("could not contact GitHub for arrk prereleases: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not find an arrk release: GitHub returned %s", response.Status)
	}
	var releases []arrkRelease
	if err := json.NewDecoder(response.Body).Decode(&releases); err != nil {
		return "", fmt.Errorf("could not read arrk releases: %w", err)
	}
	if len(releases) == 0 || releases[0].TagName == "" {
		return "", errors.New("no arrk release is available yet")
	}
	fmt.Printf("No stable release is available; using %s.\n", releases[0].TagName)
	return releases[0].TagName, nil
}

func arrkReleaseAsset(goos, goarch string) (string, error) {
	if !oneOfOS(goos, "linux", "darwin", "windows") {
		return "", fmt.Errorf("self-update is not supported on %s", goos)
	}
	if !oneOfOS(goarch, "amd64", "arm64") {
		return "", fmt.Errorf("self-update is not supported on %s processors", goarch)
	}
	extension := ".tar.gz"
	if goos == "windows" {
		extension = ".zip"
	}
	return fmt.Sprintf("arrk_%s_%s%s", goos, goarch, extension), nil
}

func oneOfOS(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}

func downloadReleaseFile(fileURL string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "arrk-updater")
	response, err := (&http.Client{}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download returned %s", response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 256<<20))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func verifyArrkChecksum(asset string, archive, checksums []byte) error {
	var expected string
	for _, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			expected = fields[0]
			break
		}
	}
	if expected == "" {
		return fmt.Errorf("no checksum found for %s in the arrk release", asset)
	}
	actual := sha256.Sum256(archive)
	if !strings.EqualFold(expected, hex.EncodeToString(actual[:])) {
		return errors.New("downloaded arrk archive failed its SHA-256 check")
	}
	return nil
}

func extractArrkBinary(asset string, archive []byte) ([]byte, error) {
	if strings.HasSuffix(asset, ".zip") {
		reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("could not open arrk release archive: %w", err)
		}
		for _, file := range reader.File {
			if filepath.Base(file.Name) != "arrk.exe" || file.FileInfo().IsDir() {
				continue
			}
			input, err := file.Open()
			if err != nil {
				return nil, err
			}
			binary, readErr := io.ReadAll(io.LimitReader(input, 128<<20))
			closeErr := input.Close()
			if readErr != nil {
				return nil, readErr
			}
			if closeErr != nil {
				return nil, closeErr
			}
			return binary, nil
		}
	} else {
		reader, err := gzip.NewReader(bytes.NewReader(archive))
		if err != nil {
			return nil, fmt.Errorf("could not open arrk release archive: %w", err)
		}
		defer reader.Close()
		tarReader := tar.NewReader(reader)
		for {
			header, err := tarReader.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("could not read arrk release archive: %w", err)
			}
			if filepath.Base(header.Name) != "arrk" || !header.FileInfo().Mode().IsRegular() {
				continue
			}
			binary, err := io.ReadAll(io.LimitReader(tarReader, 128<<20))
			if err != nil {
				return nil, err
			}
			return binary, nil
		}
	}
	return nil, errors.New("arrk release archive did not contain the expected executable")
}

func installUpdatedBinary(executable string, binary []byte) error {
	info, err := os.Stat(executable)
	if err != nil {
		return fmt.Errorf("could not inspect current arrk executable: %w", err)
	}
	mode := info.Mode().Perm()
	if runtime.GOOS == "windows" {
		mode = 0o755
	}
	staged, err := os.CreateTemp(filepath.Dir(executable), ".arrk-update-*")
	if err != nil {
		return fmt.Errorf("could not stage the updated arrk executable: %w", err)
	}
	stagedPath := staged.Name()
	cleanupStaged := true
	defer func() {
		if cleanupStaged {
			os.Remove(stagedPath)
		}
	}()
	if _, err := staged.Write(binary); err != nil {
		staged.Close()
		return fmt.Errorf("could not write updated arrk executable: %w", err)
	}
	if err := staged.Chmod(mode); err != nil {
		staged.Close()
		return fmt.Errorf("could not set executable permissions: %w", err)
	}
	if err := staged.Sync(); err != nil {
		staged.Close()
		return fmt.Errorf("could not finish writing updated arrk executable: %w", err)
	}
	if err := staged.Close(); err != nil {
		return fmt.Errorf("could not close staged arrk executable: %w", err)
	}
	if runtime.GOOS == "windows" {
		if err := scheduleWindowsReplace(os.Getpid(), stagedPath, executable); err != nil {
			return err
		}
		cleanupStaged = false
		return nil
	}
	if err := os.Rename(stagedPath, executable); err != nil {
		return fmt.Errorf("could not replace arrk at %s: %w", executable, err)
	}
	cleanupStaged = false
	return nil
}

func scheduleWindowsReplace(parentPID int, staged, target string) error {
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		return errors.New("could not find PowerShell to finish the update after arrk exits")
	}
	scriptPath := filepath.Join(filepath.Dir(target), fmt.Sprintf(".arrk-update-%d.ps1", parentPID))
	logPath := filepath.Join(os.TempDir(), fmt.Sprintf("arrk-update-%d.log", parentPID))
	script := `param([int]$ParentProcessId, [string]$Staged, [string]$Target, [string]$ScriptPath, [string]$LogPath)
$ErrorActionPreference = 'Stop'
try {
    Wait-Process -Id $ParentProcessId -ErrorAction SilentlyContinue
    Move-Item -LiteralPath $Staged -Destination $Target -Force
    [System.IO.File]::WriteAllText($LogPath, "Arrk update completed: $Target")
} catch {
    [System.IO.File]::WriteAllText($LogPath, $_.Exception.Message)
} finally {
    Remove-Item -LiteralPath $Staged -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $ScriptPath -Force -ErrorAction SilentlyContinue
}`
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		return fmt.Errorf("could not prepare the Windows update helper: %w", err)
	}
	command := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", scriptPath, strconv.Itoa(parentPID), staged, target, scriptPath, logPath)
	if err := command.Start(); err != nil {
		os.Remove(scriptPath)
		return fmt.Errorf("could not start the Windows update helper: %w", err)
	}
	return nil
}
