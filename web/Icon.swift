import AppKit

let folder = URL(fileURLWithPath: CommandLine.arguments[1])
try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)

guard let symbol = NSImage(contentsOfFile: "assets/companions.svg") else {
    fatalError("无法读取同桌图标")
}
symbol.cacheMode = .never

func draw(_ context: CGContext, pixels: Int) {
    context.scaleBy(x: CGFloat(pixels)/1024, y: CGFloat(pixels)/1024)
    let tile = CGPath(roundedRect: CGRect(x: 92, y: 92, width: 840, height: 840),
                      cornerWidth: 190, cornerHeight: 190, transform: nil)
    context.addPath(tile)
    context.clip()
    let water: CGFloat = 334
    context.setFillColor(CGColor(srgbRed: 213/255, green: 196/255, blue: 1, alpha: 1))
    context.fill(CGRect(x: 92, y: water, width: 840, height: 1024-water))
    context.setFillColor(CGColor(srgbRed: 198/255, green: 177/255, blue: 250/255, alpha: 1))
    context.fill(CGRect(x: 92, y: 0, width: 840, height: water))

    let size: CGFloat = 774
    let rect = CGRect(x: (1024-size)/2, y: water, width: size, height: size*139/244)
    symbol.draw(in: rect)
    context.saveGState()
    context.translateBy(x: 0, y: 2*water)
    context.scaleBy(x: 1, y: -1)
    symbol.draw(in: rect, from: .zero, operation: .sourceOver, fraction: 0.35)
    context.restoreGState()
    context.setFillColor(CGColor(srgbRed: 59/255, green: 26/255, blue: 158/255, alpha: 1))
    context.fill(CGRect(x: 92, y: water-5, width: 840, height: 10))
}

for size in [16, 32, 128, 256, 512] {
    for scale in [1, 2] {
        let n = size * scale
        let bitmap = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: n, pixelsHigh: n,
            bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
            colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
        NSGraphicsContext.saveGraphicsState()
        let graphics = NSGraphicsContext(bitmapImageRep: bitmap)!
        NSGraphicsContext.current = graphics
        draw(graphics.cgContext, pixels: n)
        NSGraphicsContext.restoreGraphicsState()
        let name = "icon_\(size)x\(size)"+(scale == 2 ? "@2x" : "")+".png"
        try bitmap.representation(using: .png, properties: [:])!.write(to: folder.appendingPathComponent(name))
    }
}
