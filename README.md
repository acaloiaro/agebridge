# agebridge

`agebridge` exposes [age](https://age-encryption.org) encryption, including its post-quantum hybrid recipients, to Swift. It wraps the reference Go implementation, [filippo.io/age](https://filippo.io/age), with `gomobile bind` and ships the result as a SwiftPM package.

age 1.3 added a hybrid ML-KEM-768 + X25519 recipient (`age1pq1…` recipients and `AGE-SECRET-KEY-PQ-1…` identities). Swift ports of age don't support it yet, and CryptoKit's ML-KEM needs iOS 26. Wrapping the Go library works on older iOS versions and stays interoperable with the `age` CLI.

## Usage

Add the package in `Package.swift`:

```swift
.package(url: "https://code.adriano.fyi/me/agebridge.git", from: "0.1.0")
```

```swift
import AgeBridge

let identity = try AgeCrypto.generateIdentity()
let recipient = try AgeCrypto.recipient(fromIdentity: identity)

let encrypted = try AgeCrypto.encrypt(Data("secret".utf8), recipients: [recipient])
let decrypted = try AgeCrypto.decrypt(encrypted, identities: [identity], maxSize: 1 << 20)
```

`encrypt` accepts post-quantum or classical X25519 recipients, never a mix. age rejects files addressed to both kinds. `decrypt` accepts post-quantum and legacy X25519 identities, which lets apps read old files while they move to new keys. `decrypt` throws `AgeCryptoError.noIdentityMatch` when no identity fits and `AgeCryptoError.tooLarge` when the output exceeds `maxSize`.

The package links a static Go runtime. Link `AgeBridge` into a single dynamic target, such as an app framework. Linking it into two targets embeds two Go runtimes.

## Develop

`nix develop` provides Go, the `age` CLI, and the release tools.

```sh
go test ./...
```

The Go tests include interop checks against the `age` and `age-keygen` binaries and skip when those aren't installed.

Building the xcframework needs macOS and Xcode:

```sh
scripts/build-xcframework.sh
AGEBRIDGE_XCFRAMEWORK=build/AgeBridgeCore.xcframework swift test
```

Setting `AGEBRIDGE_XCFRAMEWORK` makes `Package.swift` use the local xcframework in place of the released one. Apps can set the same variable to build against a local checkout of this package.

## Releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org). The release workflow in `.github/workflows/release.yml` runs on a GitHub mirror because only macOS runners build the xcframework. It computes the next version with `svu`, regenerates `CHANGELOG.md`, writes the release URL and checksum into `Package.swift`, pushes the release commit to Forgejo, and uploads `AgeBridgeCore.xcframework.zip` to the Forgejo release. The mirror needs a `FORGEJO_TOKEN` secret with write access to the repository.
