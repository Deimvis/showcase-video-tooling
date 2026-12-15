# showcase-video-tooling (svt)

CLI tooling for preparing seamless looping showcase videos and fitting looped videos to longer audio tracks.

## Requirements

* Go 1.26+
* ffmpeg and ffprobe in PATH (included automatically when built with Nix)

## Install

```sh
make build
make install
```

Or run via Nix:

```sh
nix build .#svt
```

## Commands

* `svt probe <media-file>`: inspect streams, resolution, frame rate, frame count, duration, and color metadata.
* `svt loop <video-file>`: convert a clip into a seamless loop using cut-and-swap crossfade (`--method crossfade`, default) or turnaround-trimmed ping-pong (`--method pingpong`). Pass `--repeat N` (`-n N`) to concatenate N cycles in uncompressed video and PCM before encoding.
* `svt repeat <video-file>...`: concatenate one or more videos N times (`-n N`) in uncompressed video and PCM without AAC seam clicks.
* `svt fit-audio <video-file>... --audio <audio-file>`: link one or more looped videos to match an audio track duration and mux that audio onto the result. By default (`--fit-mode speedup-last`), full copies play at 1.0x speed and the final looped copy speeds up to end at the exact audio duration. Alternative modes are `--fit-mode nearest-last` and `--fit-mode uniform`.
* `svt macos-wallpaper <video-file>`: export a muted Apple-compatible HEVC (`hvc1`) QuickTime `.mov` ready for macOS live-wallpaper apps (`Aerial`, `LiveWallpaper`) and the native Lock Screen Aerial swap, plus a bash install script (with `--restore` support) covering both macOS 26 Tahoe and Sonoma/Sequoia paths.
* `svt wallpaper-static <video-file>`: export crisp static PNG wallpapers for MacBook (`3456x2234`, 16:10) and phones (`1290x2796`, 9:19.5 using feathered `blur-fill` or `crop`).
* `svt macos-app <video-file>`: compile a self-contained universal (`arm64` + `x86_64`) native Swift/AVFoundation macOS `.app` (and optional `.zip`) that plays the muted looping video continuously behind desktop icons with a menu-bar pause/fill/quit control and automatic sleep pause.

## Examples

Make a seamless loop from a 10s animated clip:

```sh
svt loop clip.mp4 --crossfade-s 0.5
```

Create a 6x concatenated seamless loop directly from the source clip:

```sh
svt loop clip.mp4 --crossfade-s 0.5 --repeat 6 -o clip_loop6.mp4
```

Link a looped video to fit a 60s music track by speeding up the final looped element:

```sh
svt fit-audio clip_loop.mp4 --audio soundtrack.mp3 -o showcase.mp4
```

Fit multiple looped clips in round-robin order with a gentle 1.5s audio fade-out:

```sh
svt fit-audio scene1_loop.mp4 scene2_loop.mp4 --audio soundtrack.mp3 --audio-fade-out-s 1.5 -o showcase.mp4
```
