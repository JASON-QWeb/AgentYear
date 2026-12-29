import AppKit

let icon = NSImage(contentsOfFile: CommandLine.arguments[1])
let diskImage = URL(fileURLWithPath: CommandLine.arguments[2])
guard let icon, NSWorkspace.shared.setIcon(icon, forFile: diskImage.path, options: []) else {
    fatalError("无法写入安装包图标")
}
