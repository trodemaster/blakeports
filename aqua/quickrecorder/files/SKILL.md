---
name: quickrecorder
description: Start screen, window, app or audio recordings and change recording settings in QuickRecorder (the blakeports `quickrecorder` port) through its AppleScript interface with osascript. Use when asked to record the screen, a window or an app, capture system audio, set fps/quality/HDR/mic for QuickRecorder, or find where its recordings go. It can start a recording but cannot stop one.
---

# QuickRecorder

Menu bar and Dock screen recorder (ScreenCaptureKit), installed by the blakeports port `quickrecorder` at `/Applications/MacPorts/QuickRecorder.app`. It has **no command-line flags**. The only scripting interface is AppleScript, from the app's `Scriptable.sdef`.

## Commands

```bash
osascript -e 'tell application "QuickRecorder" to record screen numbered 1'
osascript -e 'tell application "QuickRecorder" to record screen'              # opens the screen picker
osascript -e 'tell application "QuickRecorder" to record screen area'         # opens the area selector
osascript -e 'tell application "QuickRecorder" to record application named "Safari"'
osascript -e 'tell application "QuickRecorder" to record window titled "Docs" in application "Safari"'
osascript -e 'tell application "QuickRecorder" to record system audio microphone true'
osascript -e 'tell application "QuickRecorder" to configure fps 30 quality 2 hires false'
```

| Command | Parameters |
|---|---|
| `record screen` | `numbered` (integer, 1-based). Without it, a picker opens. |
| `record screen area` | none; always opens the interactive selector |
| `record application` | `named` (exact application name). Without it, a picker opens. |
| `record window` | `titled` (exact title), `in application` (app name). Without `titled`, a picker opens. |
| `record system audio` | `microphone` (boolean, for this recording only) |
| `configure` | `hires`, `fps`, `quality` (3 high, 2 medium, 1 low), `cursor`, `sound`, `microphone`, `mic device` (name or `default`), `hdr` (macOS 15+) |

`configure` is refused while recording. Settings persist in the app's defaults.

## Limits (read before promising anything)

- **No stop command.** Recording ends only from the menu bar item, the Stop hotkey (set in the app's settings), or by quitting the app. Tell Blake how it will be stopped before starting. Do not UI-script System Events to click Stop unless asked.
- **Errors are modal dialogs, not return values.** "Already recording!", "No such window!", "No such application!", duplicate titles or an app on several screens all pop an alert and `osascript` still exits 0. A zero exit does not mean recording started; check the screen (see the `screenshot-window` skill) or the output folder.
- **Matching is exact.** Application and window names must match what ScreenCaptureKit reports; a duplicate window title falls back to the picker.
- **Needs a GUI session and Screen Recording permission** for QuickRecorder (System Settings > Privacy & Security). The port ad-hoc signs, so macOS asks again after every upgrade. It cannot run over plain SSH or in the Claude sandbox; run from the user's desktop session.
- Never start a recording unasked: it captures whatever is on screen.

## Output location

Recordings go to the `saveDirectory` default, the Desktop unless changed, in a file named `Recording at <date>` (`Capturing at` for stills).

```bash
defaults read com.lihaoyun6.QuickRecorder saveDirectory
defaults write com.lihaoyun6.QuickRecorder saveDirectory -string "$HOME/Movies"   # restart the app after
```

Other defaults keys, from the app source: `videoFormat`, `encoder`, `frameRate`, `videoQuality`, `highRes`, `showMouse`, `recordMic`, `recordWinSound`, `recordHDR`, `countdown`, `preventSleep`.

## Updating

Update through MacPorts (`quickrecorder` in blakeports), not the app's built-in Sparkle updater. The sdef can change between versions; re-check `Contents/Resources/Scriptable.sdef` in the installed app (`sdef /Applications/MacPorts/QuickRecorder.app`) if a command fails to parse.
