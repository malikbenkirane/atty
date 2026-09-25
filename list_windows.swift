import Cocoa
import ApplicationServices

let args = CommandLine.arguments
guard args.count > 1 else {
	print("Usage: ./windows_list <app_name>")
	exit(1)
}

let targetAppName = args[1]

let trusted = AXIsProcessTrusted()
guard trusted else {
    print("ERROR: Grant Accessibility permission first.")
    print("Go to System Settings → Privacy & Security → Accessibility")
    exit(1)
}

guard let app = NSWorkspace.shared.runningApplications.first(where: {
    $0.localizedName == targetAppName
}) else {
    print("App '\(targetAppName)' not found.")
    exit(1)
}

let pid = app.processIdentifier
let axApp = AXUIElementCreateApplication(pid)

var windowsValue: CFTypeRef?
let result = AXUIElementCopyAttributeValue(axApp, kAXWindowsAttribute as CFString, &windowsValue)
guard result == .success, let windows = windowsValue as? [AXUIElement] else {
    print("Failed to get windows (error: \(result.rawValue))")
    exit(1)
}

print("Windows of \(targetAppName) (pid \(pid)):")
for (i, window) in windows.enumerated() {
    var titleValue: CFTypeRef?
    AXUIElementCopyAttributeValue(window, kAXTitleAttribute as CFString, &titleValue)
    let title = (titleValue as? String) ?? "(untitled)"
    print("  [\(i)] \(title)")
}
