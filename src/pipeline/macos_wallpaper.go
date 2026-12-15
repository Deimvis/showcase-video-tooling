package pipeline

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type MacosWallpaperPlan struct {
	InputFilePath          string
	OutputFilePath         string
	InstallScriptFilePath  string
	IsWritingInstallScript bool
	SourceWidth            int
	SourceHeight           int
	TargetWidth            int
	TargetHeight           int
	FrameRate              float64
	FrameCount             int
	DurationS              float64
}

func resolveMovOutputPath(outputPath string) string {
	ext := filepath.Ext(outputPath)
	if strings.EqualFold(ext, ".mov") {
		return outputPath
	}
	if ext == "" {
		return outputPath + ".mov"
	}
	return strings.TrimSuffix(outputPath, ext) + ".mov"
}

func PlanMacosWallpaper(req models.MacosWallpaperRequest, info models.MediaInfo) (MacosWallpaperPlan, error) {
	if !info.Video.HasValue() {
		return MacosWallpaperPlan{}, fmt.Errorf("input %s has no video stream", req.InputFilePath)
	}
	video := info.Video.Value()
	if video.Width <= 0 || video.Height <= 0 || video.FrameRate <= 0 || video.FrameCount <= 0 {
		return MacosWallpaperPlan{}, fmt.Errorf("input %s has invalid video stream metadata", req.InputFilePath)
	}

	targetWidth := video.Width
	targetHeight := video.Height
	if req.TargetWidth.HasValue() {
		targetWidth = req.TargetWidth.Value()
		targetHeight = req.TargetHeight.Value()
	}

	rawOutput := media.ResolveOutputFilePath(req.OutputFilePath, req.InputFilePath, "_wallpaper")
	outputPath := resolveMovOutputPath(rawOutput)

	var scriptPath string
	if req.IsWritingInstallScript {
		if req.InstallScriptFilePath.HasValue() && req.InstallScriptFilePath.Value() != "" {
			scriptPath = req.InstallScriptFilePath.Value()
		} else {
			stem := strings.TrimSuffix(outputPath, filepath.Ext(outputPath))
			scriptPath = stem + "_install.sh"
		}
	}

	return MacosWallpaperPlan{
		InputFilePath:          req.InputFilePath,
		OutputFilePath:         outputPath,
		InstallScriptFilePath:  scriptPath,
		IsWritingInstallScript: req.IsWritingInstallScript,
		SourceWidth:            video.Width,
		SourceHeight:           video.Height,
		TargetWidth:            targetWidth,
		TargetHeight:           targetHeight,
		FrameRate:              video.FrameRate,
		FrameCount:             video.FrameCount,
		DurationS:              float64(video.FrameCount) / video.FrameRate,
	}, nil
}

func BuildMacosWallpaperFfmpegArgs(plan MacosWallpaperPlan, encode models.EncodeOptions) []string {
	var filters []string
	if plan.TargetWidth != plan.SourceWidth || plan.TargetHeight != plan.SourceHeight {
		filters = append(filters, fmt.Sprintf(
			"scale=%d:%d:flags=lanczos:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1",
			plan.TargetWidth, plan.TargetHeight, plan.TargetWidth, plan.TargetHeight,
		))
	}
	filters = append(filters, "format=yuv420p")

	return []string{
		"-i", plan.InputFilePath,
		"-vf", strings.Join(filters, ","),
		"-an",
		"-c:v", "libx265",
		"-tag:v", "hvc1",
		"-crf", strconv.Itoa(encode.Crf),
		"-preset", encode.Preset,
		"-x265-params", "log-level=error",
		"-color_range", "tv",
		"-colorspace", "bt709",
		"-color_trc", "bt709",
		"-color_primaries", "bt709",
		"-f", "mov",
		"-movflags", "+faststart",
		plan.OutputFilePath,
	}
}

func BuildMacosInstallScript(movFileName string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
DEFAULT_MOV="${SCRIPT_DIR}/%s"
BACKUP_DIR="${HOME}/.local/share/svt/aerial-backups"

detect_aerial_dir() {
  local tahoe_dir="${HOME}/Library/Application Support/com.apple.wallpaper/aerials/videos"
  local legacy_dir="/Library/Application Support/com.apple.idleassetsd/Customer/4KSDR240FPS"
  if [[ -d "${tahoe_dir}" ]]; then
    printf '%%s' "${tahoe_dir}"
    return 0
  fi
  if [[ -d "${legacy_dir}" ]]; then
    printf '%%s' "${legacy_dir}"
    return 0
  fi
  return 1
}

copy_into() {
  local src="$1"
  local dst="$2"
  if [[ -w "$(dirname "${dst}")" ]]; then
    cp -f "${src}" "${dst}"
    chmod 600 "${dst}" || true
  else
    sudo cp -f "${src}" "${dst}"
    sudo chmod 644 "${dst}" || true
  fi
}

restart_wallpaper_agent() {
  killall WallpaperAgent WallpaperVideoExtension 2>/dev/null || true
}

if [[ "${1:-}" == "--restore" ]]; then
  AERIAL_DIR="$(detect_aerial_dir)" || { echo "No macOS Aerials directory found." >&2; exit 1; }
  if [[ ! -d "${BACKUP_DIR}" ]]; then
    echo "No backups found in ${BACKUP_DIR}." >&2
    exit 1
  fi
  restored=0
  for bak in "${BACKUP_DIR}"/*.mov; do
    [[ -e "${bak}" ]] || continue
    name="$(basename "${bak}")"
    copy_into "${bak}" "${AERIAL_DIR}/${name}"
    echo "Restored ${name}"
    restored=$((restored + 1))
  done
  if [[ "${restored}" -eq 0 ]]; then
    echo "No backup .mov files found in ${BACKUP_DIR}." >&2
    exit 1
  fi
  restart_wallpaper_agent
  echo "Done. Re-select your Aerial in System Settings > Wallpaper if needed."
  exit 0
fi

MOV_PATH="${1:-${DEFAULT_MOV}}"
if [[ ! -f "${MOV_PATH}" ]]; then
  echo "Wallpaper file not found: ${MOV_PATH}" >&2
  exit 1
fi

AERIAL_DIR="$(detect_aerial_dir)" || {
  echo "macOS Aerials directory not found." >&2
  echo "Open System Settings > Wallpaper, download any Aerial video once, then re-run this script." >&2
  exit 1
}

AERIALS=()
while IFS= read -r line; do
  AERIALS+=("${line}")
done < <(find "${AERIAL_DIR}" -maxdepth 1 -type f -name '*.mov' | sort)

if [[ "${#AERIALS[@]}" -eq 0 ]]; then
  echo "No downloaded Apple Aerial videos found in: ${AERIAL_DIR}" >&2
  echo "Open System Settings > Wallpaper, download any Aerial video once, then re-run this script." >&2
  exit 1
fi

TARGET=""
if [[ "${#AERIALS[@]}" -eq 1 ]]; then
  TARGET="${AERIALS[0]}"
  echo "Replacing sole downloaded Aerial: $(basename "${TARGET}")"
else
  echo "Downloaded Apple Aerials in ${AERIAL_DIR}:"
  for i in "${!AERIALS[@]}"; do
    printf '  %%d) %%s\n' "$((i + 1))" "$(basename "${AERIALS[$i]}")"
  done
  printf 'Select Aerial number to replace [1]: '
  read -r choice
  choice="${choice:-1}"
  if ! [[ "${choice}" =~ ^[0-9]+$ ]] || (( choice < 1 || choice > ${#AERIALS[@]} )); then
    echo "Invalid selection: ${choice}" >&2
    exit 1
  fi
  TARGET="${AERIALS[$((choice - 1))]}"
fi

mkdir -p "${BACKUP_DIR}"
BACKUP_FILE="${BACKUP_DIR}/$(basename "${TARGET}")"
if [[ ! -f "${BACKUP_FILE}" ]]; then
  cp "${TARGET}" "${BACKUP_FILE}"
  echo "Backed up original Aerial to ${BACKUP_FILE}"
fi

copy_into "${MOV_PATH}" "${TARGET}"
restart_wallpaper_agent

echo ""
echo "Installed custom Aerial wallpaper."
echo "1. Open System Settings > Wallpaper and select the Aerial you replaced."
echo "2. Native macOS Aerials animate on Lock Screen and Screen Saver (and freeze on active Desktop)."
echo "3. For continuous desktop animation behind icons, open ${MOV_PATH} in Aerial (v4.2+) or LiveWallpaper."
echo "4. To undo anytime, run: $0 --restore"
`, movFileName)
}
