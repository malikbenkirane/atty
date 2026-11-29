# Swift Window Scripts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use complete-plan-execution to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Issue:** docs/issues/24.md

**Goal:** Three compiled Swift scripts (`list_windows`, `raise_window`, `close_window`) that list windows as JSON with stable `CGWindowID`s and raise/close windows by id, replacing every osascript invocation.

**Architecture:** Each script is a standalone Swift source at the repo root using `AXUIElement` APIs plus a locally declared private `_AXUIElementGetWindow` symbol to bridge AX windows to `CGWindowID`s. All diagnostics go to stderr; `list_windows` prints a bare JSON array on stdout; all scripts share one exit-code contract (0 ok, 1 not-found, 2 ambiguous, 3 no-AX-trust). atty (sub-plan 02) parses the JSON and resolves binaries relative to `os.Executable()`.

**Tech Stack:** Swift 6 / ApplicationServices / Cocoa, `swiftc` invoked via `//go:generate`, shell smoke tests with `jq` and `jq`-free greps.

---

## Contracts (read first, implement to the letter)

**Exit codes** (all three scripts): 0 = success; 1 = app not found / window not found / AX API failure / usage error; 2 = ambiguous match (documented, unreachable with numeric ids); 3 = `AXIsProcessTrusted()` false. Every nonzero exit prints one diagnostic line to **stderr** and **nothing** to stdout. Success prints **nothing** to stderr for `raise_window`/`close_window`.

**`list_windows <app>` stdout:** a JSON array of objects `{"id":<CGWindowID>,"title":"<title>"}` — empty array if the app has no windows. No header, no trailing prose.

**Private symbol declaration** (identical in all three files):

```swift
@_silgen_name("_AXUIElementGetWindow")
func _AXUIElementGetWindow(_ axWindow: AXUIElement, _ windowID: UnsafeMutablePointer<CGWindowID>) -> AXError
```

---

### Task 1: `list_windows <app>` — JSON window list with CGWindowIDs

**Files:**

- Overwrite: `list_windows.swift`

- [ ] **Step 1: Write the complete script**

Replace the entire contents of `list_windows.swift` with:

```swift
import Cocoa
import ApplicationServices

@_silgen_name("_AXUIElementGetWindow")
func _AXUIElementGetWindow(_ axWindow: AXUIElement, _ windowID: UnsafeMutablePointer<CGWindowID>) -> AXError

struct Window: Codable {
    let id: CGWindowID
    let title: String
}

func die(_ code: Int32, _ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(code)
}

let args = CommandLine.arguments
guard args.count == 2 else {
    die(1, "usage: list_windows <app_name>")
}

let appName = args[1]

guard AXIsProcessTrusted() else {
    die(3, "accessibility permission denied: grant it to this binary in System Settings → Privacy & Security → Accessibility")
}

guard let app = NSWorkspace.shared.runningApplications.first(where: {
    $0.localizedName == appName
}) else {
    die(1, "app not running: \(appName)")
}

let axApp = AXUIElementCreateApplication(app.processIdentifier)

var value: CFTypeRef?
let result = AXUIElementCopyAttributeValue(axApp, kAXWindowsAttribute as CFString, &value)
guard result == .success, let axWindows = value as? [AXUIElement] else {
    die(1, "cannot list windows of \(appName): AX error \(result.rawValue)")
}

var windows: [Window] = []
for axWindow in axWindows {
    var windowID = CGWindowID(0)
    let idResult = _AXUIElementGetWindow(axWindow, &windowID)
    guard idResult == .success else {
        die(1, "cannot resolve window id: AX error \(idResult.rawValue)")
    }
    var titleValue: CFTypeRef?
    AXUIElementCopyAttributeValue(axWindow, kAXTitleAttribute as CFString, &titleValue)
    let title = (titleValue as? String) ?? ""
    windows.append(Window(id: windowID, title: title))
}

do {
    let data = try JSONEncoder().encode(windows)
    print(String(data: data, encoding: .utf8)!)
} catch {
    die(1, "cannot encode window list: \(error)")
}
```

- [ ] **Step 2: Compile to prove it builds**

Run: `swiftc list_windows.swift -o /tmp/list_windows_test`
Expected: success, no output. Then `rm /tmp/list_windows_test`.

- [ ] **Step 3: Smoke test against a real app**

Run: `swiftc list_windows.swift -o list_windows && ./list_windows Ghostty | jq -r '.[] | "\(.id) \(.title)"'` (use `Alacritty` or any running app name instead of `Ghostty` if needed)
Expected: one `id title` line per window; window titles like `hx /Users/.../24` survive with spaces intact. Run with a bogus app to check the error path: `./list_windows NopeApp; echo "exit=$?"` — expect stderr `app not running: NopeApp`, empty stdout, `exit=1`.

- [ ] **Step 4: Commit**

Message (write via `core-commands` temp-file pattern, `jj describe --stdin < <path>`):

```
feat: list_windows script prints JSON with CGWindowIDs

Stable ids replace positional AX indexes so atty can raise the exact
window it listed. JSON keeps titles with spaces parseable.
```

---

### Task 2: `raise_window <app> <window_id>` — raise by CGWindowID

**Files:**

- Overwrite: `raise_window.swift`
- Delete afterwards: nothing (source stays; the compiled binary is a build artifact)

- [ ] **Step 1: Write the complete script**

Replace the entire contents of `raise_window.swift` with:

```swift
import Cocoa
import ApplicationServices

@_silgen_name("_AXUIElementGetWindow")
func _AXUIElementGetWindow(_ axWindow: AXUIElement, _ windowID: UnsafeMutablePointer<CGWindowID>) -> AXError

func die(_ code: Int32, _ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(code)
}

let args = CommandLine.arguments
guard args.count == 3 else {
    die(1, "usage: raise_window <app_name> <window_id>")
}

let appName = args[1]
guard let targetID = UInt32(args[2]) else {
    die(1, "window_id must be a number: \(args[2])")
}

guard AXIsProcessTrusted() else {
    die(3, "accessibility permission denied: grant it to this binary in System Settings → Privacy & Security → Accessibility")
}

guard let app = NSWorkspace.shared.runningApplications.first(where: {
    $0.localizedName == appName
}) else {
    die(1, "app not running: \(appName)")
}

let axApp = AXUIElementCreateApplication(app.processIdentifier)

var value: CFTypeRef?
let result = AXUIElementCopyAttributeValue(axApp, kAXWindowsAttribute as CFString, &value)
guard result == .success, let axWindows = value as? [AXUIElement] else {
    die(1, "cannot list windows of \(appName): AX error \(result.rawValue)")
}

var target: AXUIElement?
for axWindow in axWindows {
    var windowID = CGWindowID(0)
    guard _AXUIElementGetWindow(axWindow, &windowID) == .success else {
        continue
    }
    if windowID == targetID {
        target = axWindow
        break
    }
}

guard let window = target else {
    die(1, "no window with id \(targetID) in \(appName)")
}

app.activate()
let raise = AXUIElementPerformAction(window, kAXRaiseAction as CFString)
guard raise == .success else {
    die(1, "cannot raise window \(targetID): AX error \(raise.rawValue)")
}
```

- [ ] **Step 2: Compile to prove it builds**

Run: `swiftc raise_window.swift -o /tmp/raise_window_test`
Expected: success, no output. Then `rm /tmp/raise_window_test`.

- [ ] **Step 3: Smoke test the happy path and the miss**

Run: `swiftc raise_window.swift -o raise_window && ID=$(./list_windows Ghostty | jq -r '.[0].id') && ./raise_window Ghostty $ID; echo "exit=$?"`
Expected: the first listed Ghostty window comes to front, stdout empty, `exit=0`.
Then: `./raise_window Ghostty 99999999; echo "exit=$?"` — expect stderr `no window with id 99999999 in Ghostty`, `exit=1`.

- [ ] **Step 4: Commit**

Message (temp-file pattern):

```
feat: raise_window script raises by CGWindowID

Exact id matching removes the title/index race between listing and
raising when windows open or close mid-selection.
```

---

### Task 3: `close_window <app> <window_id>` — close by CGWindowID

**Files:**

- Create: `close_window.swift`

- [ ] **Step 1: Write the complete script**

```swift
import Cocoa
import ApplicationServices

@_silgen_name("_AXUIElementGetWindow")
func _AXUIElementGetWindow(_ axWindow: AXUIElement, _ windowID: UnsafeMutablePointer<CGWindowID>) -> AXError

func die(_ code: Int32, _ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(code)
}

let args = CommandLine.arguments
guard args.count == 3 else {
    die(1, "usage: close_window <app_name> <window_id>")
}

let appName = args[1]
guard let targetID = UInt32(args[2]) else {
    die(1, "window_id must be a number: \(args[2])")
}

guard AXIsProcessTrusted() else {
    die(3, "accessibility permission denied: grant it to this binary in System Settings → Privacy & Security → Accessibility")
}

guard let app = NSWorkspace.shared.runningApplications.first(where: {
    $0.localizedName == appName
}) else {
    die(1, "app not running: \(appName)")
}

let axApp = AXUIElementCreateApplication(app.processIdentifier)

var value: CFTypeRef?
let result = AXUIElementCopyAttributeValue(axApp, kAXWindowsAttribute as CFString, &value)
guard result == .success, let axWindows = value as? [AXUIElement] else {
    die(1, "cannot list windows of \(appName): AX error \(result.rawValue)")
}

var target: AXUIElement?
for axWindow in axWindows {
    var windowID = CGWindowID(0)
    guard _AXUIElementGetWindow(axWindow, &windowID) == .success else {
        continue
    }
    if windowID == targetID {
        target = axWindow
        break
    }
}

guard let window = target else {
    die(1, "no window with id \(targetID) in \(appName)")
}

var buttonValue: CFTypeRef?
let buttonResult = AXUIElementCopyAttributeValue(window, kAXCloseButtonAttribute as CFString, &buttonValue)
guard buttonResult == .success, let button = buttonValue as? AXUIElement else {
    die(1, "no close button on window \(targetID): AX error \(buttonResult.rawValue)")
}

let press = AXUIElementPerformAction(button, kAXPressAction as CFString)
guard press == .success else {
    die(1, "cannot press close button of window \(targetID): AX error \(press.rawValue)")
}
```

Notes: `kAXCloseButtonAttribute` ("AXCloseButton") is the window's own close button object — the exact equivalent of the osascript `first button whose subrole is "AXCloseButton"` click.

- [ ] **Step 2: Compile to prove it builds**

Run: `swiftc close_window.swift -o /tmp/close_window_test`
Expected: success, no output. Then `rm /tmp/close_window_test`.

- [ ] **Step 3: Smoke test on a disposable window**

Open a throwaway terminal window, title it uniquely (e.g. `cd /tmp && setTitle` isn't available — launch `Terminal` with a new window). Run: `ID=$(./list_windows Terminal | jq -r '.[] | select(.title | test("title-name-you-saw")) | .id')` then `./close_window Terminal $ID; echo "exit=$?"`
Expected: the target window closes, `exit=0`. Repeat with a bogus id: expect `no window with id ... in Terminal`, `exit=1`. If no Terminal-type app is available, test on any app whose closing is safe and undo-able.

- [ ] **Step 4: Commit**

Message (temp-file pattern):

```
feat: close_window script closes by CGWindowID

Replaces the osascript AXCloseButton click so atty can drop its last
osascript binding.
```

---

## Acceptance criteria (from docs/issues/24.md, script half)

- `list_windows` lists all windows of the given app with ids and titles — Task 1.
- `raise_window` raises the correct window for (app, id) — Task 2.
- Close feature parity — Task 3.
- "No osascript remains" is atty's half — sub-plan 02.
