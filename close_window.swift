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
guard buttonResult == .success, let buttonValue else {
    die(1, "no close button on window \(targetID): AX error \(buttonResult.rawValue)")
}
let button = buttonValue as! AXUIElement

let press = AXUIElementPerformAction(button, kAXPressAction as CFString)
guard press == .success else {
    die(1, "cannot press close button of window \(targetID): AX error \(press.rawValue)")
}
