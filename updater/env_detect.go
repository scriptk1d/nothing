// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// InstallMethod identifies how the currently running application binary was installed on the host.
type InstallMethod string

const (
	InstallUnknown  InstallMethod = "unknown"
	InstallRPM      InstallMethod = "rpm"
	InstallDEB      InstallMethod = "deb"
	InstallAppImage InstallMethod = "appimage"
	InstallFlatpak  InstallMethod = "flatpak"
	InstallPortable InstallMethod = "portable"
	InstallWinSetup InstallMethod = "win_setup"
	InstallMacApp   InstallMethod = "mac_app"
)

// PackageFormat classifies a downloadable GitHub Release package artifact.
type PackageFormat string

const (
	FormatUnknown       PackageFormat = "unknown"
	FormatRPM           PackageFormat = "rpm"
	FormatDEB           PackageFormat = "deb"
	FormatAppImage      PackageFormat = "appimage"
	FormatPortableTar   PackageFormat = "tar.gz"
	FormatStandaloneTar PackageFormat = "standalone.tar.gz"
	FormatWinSetup      PackageFormat = "win-setup"
	FormatWinMSI        PackageFormat = "msi"
	FormatPortableZip   PackageFormat = "portable.zip"
	FormatDMG           PackageFormat = "dmg"
	FormatMacAppZip     PackageFormat = "app.zip"
	FormatWinExe        PackageFormat = "exe"
)

// RuntimeEnv describes the detected runtime installation environment of the active process.
type RuntimeEnv struct {
	GOOS                  string
	GOARCH                string
	ExecutablePath        string
	TargetDir             string
	AppBundlePath         string // Non-empty on macOS when running inside .../App.app
	AppImagePath          string // Non-empty on Linux when running from $APPIMAGE
	FlatpakID             string // Non-empty on Linux when running inside a Flatpak sandbox
	Method                InstallMethod
	Ambiguous             bool
	PreferredDistroFormat PackageFormat // Hint on Linux when Method is ambiguous (FormatRPM / FormatDEB)
	DirWritable           bool
}

// CandidateAsset pairs a platform-compatible ReleaseAsset with its parsed PackageFormat and recommendation rank.
type CandidateAsset struct {
	Asset       ReleaseAsset
	Format      PackageFormat
	IsUniversal bool
	Recommended bool
}

// EnvProbe abstracts filesystem and package-manager queries for deterministic cross-platform tests.
type EnvProbe struct {
	GOOS             string
	GOARCH           string
	ExecutablePath   string
	AppName          string
	BinaryName       string
	AppImageEnv      string
	FlatpakID        string
	OSReleaseContent string
	ProgramFilesDirs []string
	DirWritableFn    func(dir string) bool
	FileExistsFn     func(path string) bool
	HasBinaryFn      func(name string) bool
	RunCmdFn         func(name string, args ...string) (string, error)
}

// DetectRuntimeEnvironment inspects the live host process and OS package managers to determine how the app is installed.
func DetectRuntimeEnvironment(appName, binaryName, flatpakID string) RuntimeEnv {
	exe, _ := os.Executable()
	exe = CleanExecutablePath(exe)
	if realExe, err := filepath.EvalSymlinks(exe); err == nil && strings.TrimSpace(realExe) != "" {
		exe = CleanExecutablePath(realExe)
	}
	osRel, _ := os.ReadFile("/etc/os-release")
	var pfDirs []string
	for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			pfDirs = append(pfDirs, v)
		}
	}
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		pfDirs = append(pfDirs, filepath.Join(localApp, "Programs"))
	}

	detectedFlatpak := strings.TrimSpace(os.Getenv("FLATPAK_ID"))
	if detectedFlatpak == "" {
		if _, err := os.Stat("/.flatpak-info"); err == nil {
			detectedFlatpak = strings.TrimSpace(flatpakID)
			if detectedFlatpak == "" {
				detectedFlatpak = "flatpak"
			}
		}
	}

	probe := EnvProbe{
		GOOS:             runtime.GOOS,
		GOARCH:           runtime.GOARCH,
		ExecutablePath:   exe,
		AppName:          appName,
		BinaryName:       binaryName,
		AppImageEnv:      strings.TrimSpace(os.Getenv("APPIMAGE")),
		FlatpakID:        detectedFlatpak,
		OSReleaseContent: string(osRel),
		ProgramFilesDirs: pfDirs,
		DirWritableFn:    isDirectoryWritable,
		FileExistsFn: func(p string) bool {
			st, err := os.Stat(p)
			return err == nil && !st.IsDir()
		},
		HasBinaryFn: func(name string) bool {
			_, err := exec.LookPath(name)
			return err == nil
		},
		RunCmdFn: func(name string, args ...string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
			defer cancel()
			cmd := exec.CommandContext(ctx, name, args...)
			out, err := cmd.CombinedOutput()
			return strings.TrimSpace(string(out)), err
		},
	}
	return DetectRuntimeEnvironmentWithProbe(probe)
}

// DetectRuntimeEnvironmentWithProbe classifies the installation mode from probe signals.
func DetectRuntimeEnvironmentWithProbe(p EnvProbe) RuntimeEnv {
	goos := strings.ToLower(strings.TrimSpace(p.GOOS))
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := strings.ToLower(strings.TrimSpace(p.GOARCH))
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	exe := CleanExecutablePath(p.ExecutablePath)
	targetDir := ""
	if exe != "" {
		targetDir = filepath.Dir(exe)
	}
	writable := false
	if p.DirWritableFn != nil && targetDir != "" {
		writable = p.DirWritableFn(targetDir)
	}

	env := RuntimeEnv{
		GOOS:           goos,
		GOARCH:         goarch,
		ExecutablePath: exe,
		TargetDir:      targetDir,
		DirWritable:    writable,
		Method:         InstallPortable,
	}

	switch goos {
	case "linux":
		if strings.TrimSpace(p.FlatpakID) != "" {
			env.FlatpakID = strings.TrimSpace(p.FlatpakID)
			env.Method = InstallFlatpak
			return env
		}
		if strings.TrimSpace(p.AppImageEnv) != "" {
			env.AppImagePath = strings.TrimSpace(p.AppImageEnv)
			env.TargetDir = filepath.Dir(env.AppImagePath)
			env.Method = InstallAppImage
			return env
		}
		lowRel := strings.ToLower(p.OSReleaseContent)
		if strings.Contains(lowRel, "debian") || strings.Contains(lowRel, "ubuntu") || strings.Contains(lowRel, "mint") {
			env.PreferredDistroFormat = FormatDEB
		} else if strings.Contains(lowRel, "fedora") || strings.Contains(lowRel, "rhel") || strings.Contains(lowRel, "centos") || strings.Contains(lowRel, "suse") {
			env.PreferredDistroFormat = FormatRPM
		}
		if p.RunCmdFn != nil && exe != "" {
			if p.HasBinaryFn != nil && p.HasBinaryFn("dpkg") {
				if out, err := p.RunCmdFn("dpkg", "-S", exe); err == nil && strings.Contains(out, ":") {
					env.Method = InstallDEB
					return env
				}
			}
			if p.HasBinaryFn != nil && p.HasBinaryFn("rpm") {
				if _, err := p.RunCmdFn("rpm", "-qf", exe); err == nil {
					env.Method = InstallRPM
					return env
				}
			}
		}
		if strings.HasPrefix(exe, "/usr/") || strings.HasPrefix(exe, "/opt/") {
			env.Ambiguous = true
		}
		return env

	case "darwin":
		if idx := strings.Index(exe, ".app/"); idx > 0 {
			env.AppBundlePath = exe[:idx+4]
			env.TargetDir = filepath.Dir(env.AppBundlePath)
			env.Method = InstallMacApp
			return env
		}
		env.Method = InstallPortable
		return env

	case "windows":
		lowExe := strings.ToLower(strings.ReplaceAll(exe, "/", `\`))
		for _, pf := range p.ProgramFilesDirs {
			pfNorm := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(pf), "/", `\`))
			if pfNorm != "" {
				if !strings.HasSuffix(pfNorm, `\`) {
					pfNorm += `\`
				}
				if strings.HasPrefix(lowExe, pfNorm) {
					env.Method = InstallWinSetup
					return env
				}
			}
		}
		if p.FileExistsFn != nil && targetDir != "" {
			if p.FileExistsFn(filepath.Join(targetDir, "uninstall.exe")) || p.FileExistsFn(filepath.Join(targetDir, "unins000.exe")) {
				env.Method = InstallWinSetup
				return env
			}
		}
		env.Method = InstallPortable
		return env
	}

	return env
}

func isDirectoryWritable(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	f, err := os.CreateTemp(dir, ".nothing-upd-probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// ClassifyAssetFormat parses an asset filename into (targetGOOS, PackageFormat, archHint, isUniversal).
func ClassifyAssetFormat(name string) (goos string, format PackageFormat, arch string, isUniversal bool) {
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" || strings.HasSuffix(low, ".txt") || strings.HasSuffix(low, ".sig") ||
		strings.HasSuffix(low, ".asc") || strings.HasSuffix(low, ".sha256") ||
		strings.Contains(low, "source") {
		return "", FormatUnknown, "", false
	}

	switch {
	case strings.Contains(low, "universal"):
		isUniversal = true
		arch = "universal"
	case strings.Contains(low, "loong64") || strings.Contains(low, "loongarch64"):
		arch = "loong64"
	case strings.Contains(low, "riscv64"):
		arch = "riscv64"
	case strings.Contains(low, "arm64") || strings.Contains(low, "aarch64"):
		arch = "arm64"
	case strings.Contains(low, "amd64") || strings.Contains(low, "x86_64") || strings.Contains(low, "x64"):
		arch = "amd64"
	case hasArchToken(low, "386") || hasArchToken(low, "i386") || hasArchToken(low, "i686") || hasArchToken(low, "x86"):
		arch = "386"
	}

	switch {
	case strings.HasSuffix(low, ".rpm"):
		return "linux", FormatRPM, arch, isUniversal
	case strings.HasSuffix(low, ".deb"):
		return "linux", FormatDEB, arch, isUniversal
	case strings.HasSuffix(low, ".appimage"):
		return "linux", FormatAppImage, arch, isUniversal
	case strings.HasSuffix(low, ".dmg"):
		return "darwin", FormatDMG, arch, isUniversal
	case strings.HasSuffix(low, ".msi"):
		return "windows", FormatWinMSI, arch, isUniversal
	case strings.HasSuffix(low, ".exe"):
		if strings.Contains(low, "setup") || strings.Contains(low, "installer") {
			return "windows", FormatWinSetup, arch, isUniversal
		}
		return "windows", FormatWinExe, arch, isUniversal
	case strings.HasSuffix(low, ".zip"):
		if strings.Contains(low, "darwin") || strings.Contains(low, "macos") || strings.Contains(low, "osx") {
			return "darwin", FormatMacAppZip, arch, isUniversal
		}
		if strings.Contains(low, "windows") || strings.Contains(low, "win") {
			return "windows", FormatPortableZip, arch, isUniversal
		}
		return "", FormatPortableZip, arch, isUniversal
	case strings.HasSuffix(low, ".tar.gz") || strings.HasSuffix(low, ".tgz"):
		if strings.Contains(low, "darwin") || strings.Contains(low, "macos") || strings.Contains(low, "osx") {
			return "darwin", FormatPortableTar, arch, isUniversal
		}
		if strings.Contains(low, "linux") {
			return "linux", FormatPortableTar, arch, isUniversal
		}
		return "", FormatPortableTar, arch, isUniversal
	}
	return "", FormatUnknown, arch, isUniversal
}

func hasArchToken(low, token string) bool {
	for _, part := range strings.FieldsFunc(low, func(r rune) bool {
		return r == '-' || r == '_' || r == '.'
	}) {
		if part == token {
			return true
		}
	}
	return false
}

// RankCandidateAssets filters and ranks release assets compatible with env.GOOS and env.GOARCH.
func RankCandidateAssets(assets []ReleaseAsset, env RuntimeEnv) (candidates []CandidateAsset, needsChoice bool) {
	goos := strings.ToLower(strings.TrimSpace(env.GOOS))
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := strings.ToLower(strings.TrimSpace(env.GOARCH))
	if goarch == "" {
		goarch = runtime.GOARCH
	}

	type scored struct {
		cand  CandidateAsset
		score int
	}
	var list []scored

	for _, a := range assets {
		aOS, aFmt, aArch, aUni := ClassifyAssetFormat(a.Name)
		if aFmt == FormatUnknown {
			continue
		}
		if aOS != "" && aOS != goos {
			continue
		}
		if aArch != "" && !aUni && aArch != goarch {
			continue
		}
		sc := 10
		if aArch == goarch {
			sc += 20
		} else if aUni || (goos == "darwin" && aArch == "") {
			sc += 15
		}
		sc += formatAffinityScore(aFmt, env)
		list = append(list, scored{
			cand: CandidateAsset{
				Asset:       a,
				Format:      aFmt,
				IsUniversal: aUni,
			},
			score: sc,
		})
	}

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].cand.Asset.Name < list[j].cand.Asset.Name
	})

	out := make([]CandidateAsset, 0, len(list))
	for i, s := range list {
		c := s.cand
		if i == 0 {
			c.Recommended = true
		}
		out = append(out, c)
	}
	if len(out) > 1 && env.Ambiguous {
		needsChoice = true
	}
	return out, needsChoice
}

func formatAffinityScore(f PackageFormat, env RuntimeEnv) int {
	switch env.Method {
	case InstallDEB:
		if f == FormatDEB {
			return 100
		}
	case InstallRPM:
		if f == FormatRPM {
			return 100
		}
	case InstallAppImage:
		if f == FormatAppImage {
			return 100
		}
	case InstallMacApp:
		if f == FormatMacAppZip {
			return 100
		}
		if f == FormatDMG {
			return 80
		}
	case InstallWinSetup:
		if f == FormatWinSetup {
			return 100
		}
		if f == FormatWinMSI {
			return 85
		}
	case InstallPortable:
		switch f {
		case FormatPortableTar, FormatPortableZip, FormatWinExe:
			return 90
		}
	}
	if env.PreferredDistroFormat != "" && f == env.PreferredDistroFormat {
		return 40
	}
	return 0
}
