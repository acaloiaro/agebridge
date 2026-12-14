// swift-tools-version:5.9
import Foundation
import PackageDescription

let releaseVersion = "0.1.0"
let releaseChecksum = "ed81802b1bd71c5c7af809ca1d9d167ff5eb8652211a640f6f51a9920c061878"

let localXCFramework = ProcessInfo.processInfo.environment["AGEBRIDGE_XCFRAMEWORK"]

let coreTarget: Target = {
    if let localXCFramework {
        return .binaryTarget(name: "AgeBridgeCore", path: localXCFramework)
    }
    return .binaryTarget(
        name: "AgeBridgeCore",
        url: "https://code.adriano.fyi/me/agebridge/releases/download/v\(releaseVersion)/AgeBridgeCore.xcframework.zip",
        checksum: releaseChecksum
    )
}()

let package = Package(
    name: "AgeBridge",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "AgeBridge", targets: ["AgeBridge"]),
    ],
    targets: [
        coreTarget,
        .target(name: "AgeBridge", dependencies: ["AgeBridgeCore"]),
        .testTarget(name: "AgeBridgeTests", dependencies: ["AgeBridge"]),
    ]
)
