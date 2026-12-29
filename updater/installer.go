// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const maxPortableExtractBytes = int64(512 << 20) // 512 MiB cap against decompression bombs

// ErrElevationRequired indicates that installing a system package (.rpm/.deb) requires administrator privileges.
var ErrElevationRequired = errors.New("updater: administrator privilege is required to install system package")

// ErrFlatpakManagedUpdate indicates that in-app self-update is disabled inside a Flatpak sandbox.
var ErrFlatpakManagedUpdate = errors.New("updater: updates are managed by Flatpak")

// DownloadProgress reports live streaming download telemetry to the UI.
type DownloadProgress struct {
	Downloaded  int64
	Total       int64
	BytesPerSec int64
	Percent     float64
	Verifying   bool
}

// DownloadedUpdate represents a verified local update package ready to be applied.
type DownloadedUpdate struct {
	Version        string
	Asset          ReleaseAsset
	Format         PackageFormat
	LocalPath      string
	SHA256Hex      string
	SHA256Verified bool
	Env            RuntimeEnv
}

// ApplyOptions configures target directory preservation, binary matching, privilege escalation, and test hooks.
type ApplyOptions struct {
	BinaryName       string
	SudoPassword     string
	TargetInstallDir string
	InteractiveSetup bool
	AllowDowngrade   bool
	PrivilegedRunner func(ctx context.Context, script string, sudoPassword string) (string, error)
}

// ApplyResult describes how to relaunch the application once ApplyUpdate succeeds.
type ApplyResult struct {
	RelaunchBin   string
	RelaunchArgs  []string
	ExternalAsync bool
	Summary       string
}

// VerifyManifestEd25519 verifies a detached raw, hex-encoded, or base64-encoded Ed25519 signature over manifestBytes.
func VerifyManifestEd25519(manifestBytes, sigPayload []byte, pubKeyHex string) error {
	pubRaw, err := hex.DecodeString(strings.TrimSpace(pubKeyHex))
	if err != nil || len(pubRaw) != ed25519.PublicKeySize {
		return errors.New("updater: invalid Ed25519 public key")
	}
	sig := sigPayload
	if len(sig) != ed25519.SignatureSize {
		trimmed := strings.TrimSpace(string(sigPayload))
		if fields := strings.Fields(trimmed); len(fields) > 0 {
			trimmed = fields[0]
		}
		if decHex, hErr := hex.DecodeString(trimmed); hErr == nil && len(decHex) == ed25519.SignatureSize {
			sig = decHex
		} else if decB64, bErr := base64.StdEncoding.DecodeString(trimmed); bErr == nil && len(decB64) == ed25519.SignatureSize {
			sig = decB64
		}
	}
	if len(sig) != ed25519.SignatureSize || !ed25519.Verify(ed25519.PublicKey(pubRaw), manifestBytes, sig) {
		return errors.New("updater: Ed25519 manifest signature verification failed")
	}
	return nil
}

// CleanupStaleUpdateArtifacts silently deletes any `<exe>.old` left behind by a prior Windows/portable update.
func CleanupStaleUpdateArtifacts() {
	exe, err := os.Executable()
	if err != nil || strings.TrimSpace(exe) == "" {
		return
	}
	clean := CleanExecutablePath(exe)
	_ = os.Remove(clean + ".old")
	if realExe, rErr := filepath.EvalSymlinks(clean); rErr == nil && realExe != "" && realExe != clean {
		_ = os.Remove(CleanExecutablePath(realExe) + ".old")
	}
}

// ParseSHA256Manifest parses a standard `SHA256SUMS.txt` file into filename -> lowercase hex digest.
func ParseSHA256Manifest(body string) map[string]string {
	out := make(map[string]string)
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hashHex := strings.ToLower(strings.TrimSpace(fields[0]))
		if len(hashHex) != 64 {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		name = filepath.Base(name)
		out[name] = hashHex
	}
	return out
}

// DownloadUpdate streams cand.Asset into a temporary directory, reports live DownloadProgress,
// and verifies SHA-256 against res.ChecksumsURL when available (plus optional Ed25519 signature).
func DownloadUpdate(
	ctx context.Context,
	res Result,
	cand CandidateAsset,
	client *http.Client,
	ed25519PubKeyHex string,
	onProgress func(DownloadProgress),
) (DownloadedUpdate, error) {
	if strings.TrimSpace(cand.Asset.DownloadURL) == "" {
		return DownloadedUpdate{}, errors.New("updater: missing asset download URL")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}

	tmpDir, err := os.MkdirTemp("", "nothing-updater-*")
	if err != nil {
		return DownloadedUpdate{}, fmt.Errorf("updater: create temp dir: %w", err)
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(tmpDir)
		}
	}()
	safeName := filepath.Base(strings.TrimSpace(cand.Asset.Name))
	if safeName == "" || safeName == "." || safeName == "/" {
		safeName = "update.bin"
	}
	destPath := filepath.Join(tmpDir, safeName)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cand.Asset.DownloadURL, nil)
	if err != nil {
		return DownloadedUpdate{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return DownloadedUpdate{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return DownloadedUpdate{}, fmt.Errorf("updater: download returned HTTP %d", resp.StatusCode)
	}

	total := cand.Asset.Size
	if total <= 0 && resp.ContentLength > 0 {
		total = resp.ContentLength
	}

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return DownloadedUpdate{}, err
	}

	hasher := sha256.New()
	buf := make([]byte, 32*1024)
	var downloaded int64
	started := time.Now()
	lastReport := time.Time{}

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if downloaded+int64(n) > maxPortableExtractBytes {
				_ = f.Close()
				return DownloadedUpdate{}, fmt.Errorf("updater: download exceeds maximum allowed size (%d bytes)", maxPortableExtractBytes)
			}
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				return DownloadedUpdate{}, wErr
			}
			_, _ = hasher.Write(buf[:n])
			downloaded += int64(n)
			if onProgress != nil && (time.Since(lastReport) >= 80*time.Millisecond || rErr == io.EOF) {
				elapsed := time.Since(started).Seconds()
				var bps int64
				if elapsed > 0.01 {
					bps = int64(float64(downloaded) / elapsed)
				}
				pct := 0.0
				if total > 0 {
					pct = float64(downloaded) * 100.0 / float64(total)
					if pct > 100 {
						pct = 100
					}
				}
				onProgress(DownloadProgress{
					Downloaded:  downloaded,
					Total:       total,
					BytesPerSec: bps,
					Percent:     pct,
				})
				lastReport = time.Now()
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = f.Close()
			return DownloadedUpdate{}, rErr
		}
	}
	if err := f.Close(); err != nil {
		return DownloadedUpdate{}, err
	}

	gotHex := hex.EncodeToString(hasher.Sum(nil))
	verified := false

	requireSigned := strings.TrimSpace(ed25519PubKeyHex) != ""
	if requireSigned && strings.TrimSpace(res.ChecksumsURL) == "" {
		return DownloadedUpdate{}, errors.New("updater: Ed25519 verification is enabled but release has no ChecksumsURL")
	}

	if strings.TrimSpace(res.ChecksumsURL) != "" {
		if onProgress != nil {
			onProgress(DownloadProgress{
				Downloaded: downloaded,
				Total:      total,
				Percent:    100,
				Verifying:  true,
			})
		}
		mReq, err := http.NewRequestWithContext(ctx, http.MethodGet, res.ChecksumsURL, nil)
		if err != nil {
			return DownloadedUpdate{}, err
		}
		mResp, err := client.Do(mReq)
		if err != nil {
			return DownloadedUpdate{}, fmt.Errorf("updater: fetch checksums: %w", err)
		}
		mBody, mReadErr := io.ReadAll(io.LimitReader(mResp.Body, 1<<20))
		_ = mResp.Body.Close()
		if mResp.StatusCode != http.StatusOK || mReadErr != nil {
			return DownloadedUpdate{}, fmt.Errorf("updater: checksums fetch failed (HTTP %d)", mResp.StatusCode)
		}

		if requireSigned {
			sigURL := strings.TrimSpace(res.SignatureURL)
			if sigURL == "" {
				sigURL = res.ChecksumsURL + ".sig"
			}
			sReq, sErr := http.NewRequestWithContext(ctx, http.MethodGet, sigURL, nil)
			if sErr != nil {
				return DownloadedUpdate{}, sErr
			}
			sResp, sErr := client.Do(sReq)
			if sErr != nil {
				return DownloadedUpdate{}, fmt.Errorf("updater: fetch manifest signature: %w", sErr)
			}
			sBody, sReadErr := io.ReadAll(io.LimitReader(sResp.Body, 4096))
			_ = sResp.Body.Close()
			if sResp.StatusCode != http.StatusOK || sReadErr != nil {
				return DownloadedUpdate{}, fmt.Errorf("updater: manifest signature unavailable (HTTP %d)", sResp.StatusCode)
			}
			if vErr := VerifyManifestEd25519(mBody, sBody, ed25519PubKeyHex); vErr != nil {
				return DownloadedUpdate{}, vErr
			}
		}

		sums := ParseSHA256Manifest(string(mBody))
		if expected, ok := sums[safeName]; ok {
			if subtle.ConstantTimeCompare([]byte(strings.ToLower(gotHex)), []byte(strings.ToLower(expected))) != 1 {
				return DownloadedUpdate{}, fmt.Errorf("updater: SHA-256 mismatch for %s (got %s, expected %s)", safeName, gotHex, expected)
			}
			verified = true
		} else if requireSigned {
			return DownloadedUpdate{}, fmt.Errorf("updater: asset %q missing from signed SHA-256 manifest", safeName)
		}
	}

	success = true
	return DownloadedUpdate{
		Version:        res.LatestVersion,
		Asset:          cand.Asset,
		Format:         cand.Format,
		LocalPath:      destPath,
		SHA256Hex:      gotHex,
		SHA256Verified: verified,
		Env:            res.Env,
	}, nil
}

// ApplyUpdate installs a previously downloaded update according to dl.Format and dl.Env.
func ApplyUpdate(ctx context.Context, dl DownloadedUpdate, opts ApplyOptions) (ApplyResult, error) {
	if dl.Env.Method == InstallFlatpak {
		return ApplyResult{}, ErrFlatpakManagedUpdate
	}
	if strings.TrimSpace(dl.LocalPath) == "" {
		return ApplyResult{}, errors.New("updater: local update file path is empty")
	}

	targetExe := CleanExecutablePath(dl.Env.ExecutablePath)
	if targetExe == "" {
		if exe, err := os.Executable(); err == nil {
			targetExe = CleanExecutablePath(exe)
		}
	}
	if strings.TrimSpace(opts.TargetInstallDir) != "" && targetExe != "" {
		targetExe = filepath.Join(strings.TrimSpace(opts.TargetInstallDir), filepath.Base(targetExe))
	}

	switch dl.Format {
	case FormatAppImage:
		dst := dl.Env.AppImagePath
		if dst == "" {
			dst = targetExe
		}
		if err := atomicReplaceExecutable(dl.LocalPath, dst); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: dst, Summary: "AppImage updated"}, nil

	case FormatWinExe:
		if err := atomicReplaceExecutable(dl.LocalPath, targetExe); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: targetExe, Summary: "Executable updated"}, nil

	case FormatPortableTar, FormatStandaloneTar:
		extracted, err := extractBinaryFromTarGz(dl.LocalPath, opts.BinaryName, filepath.Base(targetExe))
		if err != nil {
			return ApplyResult{}, err
		}
		if err := atomicReplaceExecutable(extracted, targetExe); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: targetExe, Summary: "Portable archive extracted and applied"}, nil

	case FormatPortableZip:
		extracted, err := extractBinaryFromZip(dl.LocalPath, opts.BinaryName, filepath.Base(targetExe))
		if err != nil {
			return ApplyResult{}, err
		}
		if err := atomicReplaceExecutable(extracted, targetExe); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: targetExe, Summary: "Portable zip extracted and applied"}, nil

	case FormatDEB:
		if opts.PrivilegedRunner == nil {
			return ApplyResult{}, ErrElevationRequired
		}
		script := fmt.Sprintf("dpkg -i %s || apt-get install -f -y", posixSingleQuote(dl.LocalPath))
		if _, err := opts.PrivilegedRunner(ctx, script, opts.SudoPassword); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: targetExe, Summary: "DEB package installed"}, nil

	case FormatRPM:
		if opts.PrivilegedRunner == nil {
			return ApplyResult{}, ErrElevationRequired
		}
		flag := "-Uvh"
		if opts.AllowDowngrade {
			flag = "-Uvh --oldpackage"
		}
		script := fmt.Sprintf("rpm %s %s", flag, posixSingleQuote(dl.LocalPath))
		if _, err := opts.PrivilegedRunner(ctx, script, opts.SudoPassword); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{RelaunchBin: targetExe, Summary: "RPM package installed"}, nil

	case FormatWinSetup:
		args := []string{}
		if !opts.InteractiveSetup {
			args = append(args, "/S")
		}
		if dir := strings.TrimSpace(opts.TargetInstallDir); dir != "" {
			args = append(args, "/D="+dir)
		}
		cmd := exec.Command(dl.LocalPath, args...)
		detachSubprocess(cmd)
		if err := cmd.Start(); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{ExternalAsync: true, Summary: "Windows installer launched"}, nil

	default:
		return ApplyResult{}, fmt.Errorf("updater: unsupported package format %q", dl.Format)
	}
}

func atomicReplaceExecutable(newBinPath, targetPath string) error {
	if strings.TrimSpace(targetPath) == "" {
		return errors.New("updater: target executable path is empty")
	}
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	staged := targetPath + ".new"
	if err := copyFileWithMode(newBinPath, staged, 0o755); err != nil {
		return err
	}
	oldPath := targetPath + ".old"
	_ = os.Remove(oldPath)
	if _, err := os.Stat(targetPath); err == nil {
		if err := os.Rename(targetPath, oldPath); err != nil {
			_ = os.Remove(staged)
			return err
		}
	}
	if err := os.Rename(staged, targetPath); err != nil {
		_ = os.Rename(oldPath, targetPath)
		_ = os.Remove(staged)
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Remove(oldPath)
	}
	return nil
}

func copyFileWithMode(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(in, maxPortableExtractBytes)); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func extractBinaryFromTarGz(archivePath, preferredName, fallbackBase string) (string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", err
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)

	outDir := filepath.Dir(archivePath)
	var firstExec string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(hdr.Name)
		match := matchesBinaryCandidate(base, preferredName, fallbackBase)
		isExec := hdr.Mode&0o111 != 0
		if !match && (!isExec || firstExec != "") {
			continue
		}
		dst := filepath.Join(outDir, "extracted-"+base)
		outF, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(outF, io.LimitReader(tr, maxPortableExtractBytes)); err != nil {
			_ = outF.Close()
			return "", err
		}
		_ = outF.Close()
		if match {
			return dst, nil
		}
		firstExec = dst
	}
	if firstExec != "" {
		return firstExec, nil
	}
	return "", errors.New("updater: no executable binary found in tar.gz archive")
}

func extractBinaryFromZip(archivePath, preferredName, fallbackBase string) (string, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = zr.Close() }()

	outDir := filepath.Dir(archivePath)
	var firstCandidate string
	remaining := int64(maxPortableExtractBytes)
	for _, f := range zr.File {
		mode := f.Mode()
		if f.FileInfo().IsDir() || mode&os.ModeSymlink != 0 {
			continue
		}
		if mode&os.ModeType != 0 && !mode.IsRegular() {
			continue
		}
		base := filepath.Base(f.Name)
		if base == "" || base == "." || base == ".." || base == "/" {
			continue
		}
		match := matchesBinaryCandidate(base, preferredName, fallbackBase)
		isExec := strings.HasSuffix(strings.ToLower(base), ".exe") || f.Mode()&0o111 != 0
		if !match && (!isExec || firstCandidate != "") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		dst := filepath.Join(outDir, "extracted-"+base)
		outF, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			_ = rc.Close()
			return "", err
		}
		nCopied, cpErr := io.Copy(outF, io.LimitReader(rc, remaining))
		remaining -= nCopied
		_ = rc.Close()
		_ = outF.Close()
		if cpErr != nil {
			return "", cpErr
		}
		if match {
			return dst, nil
		}
		firstCandidate = dst
	}
	if firstCandidate != "" {
		return firstCandidate, nil
	}
	return "", errors.New("updater: no executable binary found in zip archive")
}

func matchesBinaryCandidate(base, preferred, fallback string) bool {
	bLow := strings.ToLower(strings.TrimSuffix(base, ".exe"))
	if p := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(preferred), ".exe")); p != "" && bLow == p {
		return true
	}
	if fb := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(fallback), ".exe")); fb != "" && bLow == fb {
		return true
	}
	return false
}

// SpawnDetachedRelaunchAfterPIDExit starts a detached helper that waits briefly for pid to exit
// and then launches binPath with args.
func posixSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func psEncodeUTF16LEBase64(script string) string {
	u16 := utf16.Encode([]rune(script))
	buf := make([]byte, len(u16)*2)
	for i, v := range u16 {
		buf[2*i] = byte(v)
		buf[2*i+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

func psDoubleQuoteLiteral(s string) string {
	// Use base64-decoded UTF-8 strings inside PowerShell so arbitrary paths/args can never break quoting.
	b64 := base64.StdEncoding.EncodeToString([]byte(s))
	return fmt.Sprintf("[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String('%s'))", b64)
}

func SpawnDetachedRelaunchAfterPIDExit(pid int, binPath string, args []string) error {
	if strings.TrimSpace(binPath) == "" {
		return errors.New("updater: relaunch binary path is empty")
	}
	if runtime.GOOS == "windows" {
		var sb strings.Builder
		fmt.Fprintf(&sb, "try { Wait-Process -Id %d -Timeout 15 -ErrorAction SilentlyContinue } catch {}; ", pid)
		fmt.Fprintf(&sb, "$bin = %s; ", psDoubleQuoteLiteral(binPath))
		if len(args) > 0 {
			sb.WriteString("$argList = @(")
			for i, a := range args {
				if i > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(psDoubleQuoteLiteral(a))
			}
			sb.WriteString("); Start-Process -FilePath $bin -ArgumentList $argList")
		} else {
			sb.WriteString("Start-Process -FilePath $bin")
		}
		encoded := psEncodeUTF16LEBase64(sb.String())
		cmd := exec.Command("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-EncodedCommand", encoded)
		detachSubprocess(cmd)
		return cmd.Start()
	}
	shScript := `pid="$1"; shift; i=0; while kill -0 "$pid" 2>/dev/null && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; exec "$@"`
	shArgs := make([]string, 0, 4+len(args))
	shArgs = append(shArgs, "-c", shScript, "_", strconv.Itoa(pid), binPath)
	shArgs = append(shArgs, args...)
	cmd := exec.Command("/bin/sh", shArgs...)
	detachSubprocess(cmd)
	return cmd.Start()
}

// FormatByteSize formats byte counts into compact human-readable strings (e.g. "14.2 MB").
func FormatByteSize(n int64) string {
	switch {
	case n >= 1<<30:
		return strconv.FormatFloat(float64(n)/float64(1<<30), 'f', 2, 64) + " GB"
	case n >= 1<<20:
		return strconv.FormatFloat(float64(n)/float64(1<<20), 'f', 1, 64) + " MB"
	case n >= 1<<10:
		return strconv.FormatFloat(float64(n)/float64(1<<10), 'f', 0, 64) + " KB"
	default:
		return strconv.FormatInt(n, 10) + " B"
	}
}
