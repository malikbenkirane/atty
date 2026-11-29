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
