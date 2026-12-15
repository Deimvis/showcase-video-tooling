package pipeline

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type MacosAppPlan struct {
	InputFilePath string
	AppPath       string
	ZipFilePath   string
	AppName       string
	ExecName      string
	BundleId      string
	SourceWidth   int
	SourceHeight  int
	TargetWidth   int
	TargetHeight  int
	FrameRate     float64
	FrameCount    int
	DurationS     float64
	IsDirectCopy  bool
	IsCreatingZip bool
}

func sanitizeExecName(appName string) string {
	var b strings.Builder
	for _, r := range appName {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if isAlphaNum || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	res := b.String()
	if res == "" {
		return "WallpaperApp"
	}
	return res
}

func xmlEscape(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(s)
}

func PlanMacosApp(req models.MacosAppRequest, info models.MediaInfo) (MacosAppPlan, error) {
	if !info.Video.HasValue() {
		return MacosAppPlan{}, fmt.Errorf("input %s has no video stream", req.InputFilePath)
	}
	video := info.Video.Value()
	if video.Width <= 0 || video.Height <= 0 || video.FrameRate <= 0 || video.FrameCount <= 0 {
		return MacosAppPlan{}, fmt.Errorf("input %s has invalid video stream metadata", req.InputFilePath)
	}

	targetWidth := video.Width
	targetHeight := video.Height
	isResizing := false
	if req.TargetWidth.HasValue() {
		targetWidth = req.TargetWidth.Value()
		targetHeight = req.TargetHeight.Value()
		isResizing = targetWidth != video.Width || targetHeight != video.Height
	}

	appPath := filepath.Join(filepath.Dir(req.InputFilePath), req.AppName+".app")
	if req.OutputAppPath.HasValue() && req.OutputAppPath.Value() != "" {
		appPath = req.OutputAppPath.Value()
		if !strings.HasSuffix(appPath, ".app") {
			appPath += ".app"
		}
	}

	var zipPath string
	if req.IsCreatingZip {
		zipPath = strings.TrimSuffix(appPath, ".app") + ".zip"
	}

	isMov := strings.EqualFold(filepath.Ext(req.InputFilePath), ".mov")
	isDirectCopy := isMov && video.CodecName == "hevc" && !info.Audio.HasValue() && !isResizing

	return MacosAppPlan{
		InputFilePath: req.InputFilePath,
		AppPath:       appPath,
		ZipFilePath:   zipPath,
		AppName:       req.AppName,
		ExecName:      sanitizeExecName(req.AppName),
		BundleId:      req.BundleId,
		SourceWidth:   video.Width,
		SourceHeight:  video.Height,
		TargetWidth:   targetWidth,
		TargetHeight:  targetHeight,
		FrameRate:     video.FrameRate,
		FrameCount:    video.FrameCount,
		DurationS:     float64(video.FrameCount) / video.FrameRate,
		IsDirectCopy:  isDirectCopy,
		IsCreatingZip: req.IsCreatingZip,
	}, nil
}

func BuildMacosAppInfoPlist(appName string, bundleId string, execName string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleDevelopmentRegion</key>
	<string>en</string>
	<key>CFBundleDisplayName</key>
	<string>%s</string>
	<key>CFBundleExecutable</key>
	<string>%s</string>
	<key>CFBundleIdentifier</key>
	<string>%s</string>
	<key>CFBundleInfoDictionaryVersion</key>
	<string>6.0</string>
	<key>CFBundleName</key>
	<string>%s</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>1.0.0</string>
	<key>CFBundleVersion</key>
	<string>1</string>
	<key>LSMinimumSystemVersion</key>
	<string>13.0</string>
	<key>LSUIElement</key>
	<true/>
	<key>NSHighResolutionCapable</key>
	<true/>
</dict>
</plist>
`, xmlEscape(appName), xmlEscape(execName), xmlEscape(bundleId), xmlEscape(appName))
}

func BuildMacosAppSwiftSource(appName string) string {
	escapedName := strings.ReplaceAll(appName, "\\", "\\\\")
	escapedName = strings.ReplaceAll(escapedName, "\"", "\\\"")
	return fmt.Sprintf(`import AppKit
import AVFoundation
import CoreGraphics

@MainActor
final class WallpaperAppDelegate: NSObject, NSApplicationDelegate {
    private var windows: [NSWindow] = []
    private var playerLayers: [AVPlayerLayer] = []
    private var queuePlayer: AVQueuePlayer?
    private var playerLooper: AVPlayerLooper?
    private var statusItem: NSStatusItem?
    private var togglePlayItem: NSMenuItem?
    private var toggleGravityItem: NSMenuItem?
    private var isPausedByUser = false
    private var isFillMode = true

    func applicationDidFinishLaunching(_ notification: Notification) {
        setupPlayer()
        rebuildWindows()
        setupStatusBar()
        observeSystemEvents()
        queuePlayer?.play()
    }

    func applicationWillTerminate(_ notification: Notification) {
        queuePlayer?.pause()
    }

    private func setupPlayer() {
        guard let url = Bundle.main.url(forResource: "wallpaper", withExtension: "mov") else {
            let alert = NSAlert()
            alert.messageText = "Missing wallpaper.mov resource"
            alert.runModal()
            NSApp.terminate(nil)
            return
        }
        let item = AVPlayerItem(url: url)
        let player = AVQueuePlayer()
        player.isMuted = true
        player.actionAtItemEnd = .none
        player.preventsDisplaySleepDuringVideoPlayback = false
        let looper = AVPlayerLooper(player: player, templateItem: item)
        self.queuePlayer = player
        self.playerLooper = looper
    }

    private func rebuildWindows() {
        for window in windows {
            window.orderOut(nil)
        }
        windows.removeAll()
        playerLayers.removeAll()

        guard let player = queuePlayer else { return }
        let desktopLevel = NSWindow.Level(rawValue: Int(CGWindowLevelForKey(.desktopWindow)))
        let gravity: AVLayerVideoGravity = isFillMode ? .resizeAspectFill : .resizeAspect

        for screen in NSScreen.screens {
            let window = NSWindow(
                contentRect: screen.frame,
                styleMask: [.borderless],
                backing: .buffered,
                defer: false,
                screen: screen
            )
            window.setFrame(screen.frame, display: true)
            window.level = desktopLevel
            window.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle]
            window.ignoresMouseEvents = true
            window.isOpaque = true
            window.backgroundColor = .black
            window.hasShadow = false

            let view = NSView(frame: NSRect(origin: .zero, size: screen.frame.size))
            view.wantsLayer = true
            let layer = AVPlayerLayer(player: player)
            layer.frame = view.bounds
            layer.autoresizingMask = [.layerWidthSizable, .layerHeightSizable]
            layer.videoGravity = gravity
            view.layer?.addSublayer(layer)

            window.contentView = view
            window.orderFront(nil)
            windows.append(window)
            playerLayers.append(layer)
        }
    }

    private func setupStatusBar() {
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        if let button = item.button {
            if let image = NSImage(systemSymbolName: "sparkles.tv", accessibilityDescription: "%s") {
                image.isTemplate = true
                button.image = image
            } else {
                button.title = "SVT"
            }
        }

        let menu = NSMenu()
        let header = NSMenuItem(title: "%s", action: nil, keyEquivalent: "")
        header.isEnabled = false
        menu.addItem(header)
        menu.addItem(.separator())

        let playItem = NSMenuItem(title: "Pause", action: #selector(togglePlayPause), keyEquivalent: "p")
        playItem.target = self
        menu.addItem(playItem)
        self.togglePlayItem = playItem

        let gravityItem = NSMenuItem(title: "Switch to Fit Screen", action: #selector(toggleVideoGravity), keyEquivalent: "f")
        gravityItem.target = self
        menu.addItem(gravityItem)
        self.toggleGravityItem = gravityItem

        menu.addItem(.separator())
        let quitItem = NSMenuItem(title: "Quit", action: #selector(quitApp), keyEquivalent: "q")
        quitItem.target = self
        menu.addItem(quitItem)

        item.menu = menu
        self.statusItem = item
    }

    private func observeSystemEvents() {
        NotificationCenter.default.addObserver(
            self,
            selector: #selector(handleScreenChange),
            name: NSApplication.didChangeScreenParametersNotification,
            object: nil
        )
        let wsCenter = NSWorkspace.shared.notificationCenter
        wsCenter.addObserver(
            self,
            selector: #selector(handleScreenSleep),
            name: NSWorkspace.screensDidSleepNotification,
            object: nil
        )
        wsCenter.addObserver(
            self,
            selector: #selector(handleScreenWake),
            name: NSWorkspace.screensDidWakeNotification,
            object: nil
        )
    }

    @objc private func togglePlayPause() {
        isPausedByUser.toggle()
        if isPausedByUser {
            queuePlayer?.pause()
            togglePlayItem?.title = "Resume"
        } else {
            queuePlayer?.play()
            togglePlayItem?.title = "Pause"
        }
    }

    @objc private func toggleVideoGravity() {
        isFillMode.toggle()
        let gravity: AVLayerVideoGravity = isFillMode ? .resizeAspectFill : .resizeAspect
        for layer in playerLayers {
            layer.videoGravity = gravity
        }
        toggleGravityItem?.title = isFillMode ? "Switch to Fit Screen" : "Switch to Fill Screen"
    }

    @objc private func handleScreenChange() {
        rebuildWindows()
    }

    @objc private func handleScreenSleep() {
        queuePlayer?.pause()
    }

    @objc private func handleScreenWake() {
        if !isPausedByUser {
            queuePlayer?.play()
        }
    }

    @objc private func quitApp() {
        NSApp.terminate(nil)
    }
}

MainActor.assumeIsolated {
    let app = NSApplication.shared
    app.setActivationPolicy(.accessory)
    let delegate = WallpaperAppDelegate()
    app.delegate = delegate
    app.run()
}
`, escapedName, escapedName)
}
