import AgeBridge
import XCTest

final class AgeCryptoTests: XCTestCase {
    private let plain = Data("Hello World!".utf8)

    func testGeneratedIdentityIsPostQuantum() throws {
        let identity = try AgeCrypto.generateIdentity()
        let recipient = try AgeCrypto.recipient(fromIdentity: identity)

        XCTAssertTrue(identity.hasPrefix("AGE-SECRET-KEY-PQ-1"))
        XCTAssertTrue(recipient.hasPrefix("age1pq1"))
        XCTAssertTrue(AgeCrypto.isPostQuantumRecipient(recipient))
        XCTAssertFalse(AgeCrypto.isLegacyIdentity(identity))
    }

    func testRoundTrip() throws {
        let identity = try AgeCrypto.generateIdentity()
        let recipient = try AgeCrypto.recipient(fromIdentity: identity)

        let encrypted = try AgeCrypto.encrypt(plain, recipients: [recipient])
        let decrypted = try AgeCrypto.decrypt(encrypted, identities: [identity], maxSize: 1024)

        XCTAssertEqual(decrypted, plain)
    }

    func testMultipleRecipients() throws {
        let identityA = try AgeCrypto.generateIdentity()
        let identityB = try AgeCrypto.generateIdentity()
        let recipients = try [identityA, identityB].map { try AgeCrypto.recipient(fromIdentity: $0) }

        let encrypted = try AgeCrypto.encrypt(plain, recipients: recipients)

        XCTAssertEqual(try AgeCrypto.decrypt(encrypted, identities: [identityA], maxSize: 1024), plain)
        XCTAssertEqual(try AgeCrypto.decrypt(encrypted, identities: [identityB], maxSize: 1024), plain)
    }

    func testWrongIdentityThrowsNoIdentityMatch() throws {
        let identity = try AgeCrypto.generateIdentity()
        let other = try AgeCrypto.generateIdentity()
        let recipient = try AgeCrypto.recipient(fromIdentity: identity)
        let encrypted = try AgeCrypto.encrypt(plain, recipients: [recipient])

        XCTAssertThrowsError(try AgeCrypto.decrypt(encrypted, identities: [other], maxSize: 1024)) {
            XCTAssertEqual($0 as? AgeCryptoError, .noIdentityMatch)
        }
    }

    func testSizeLimitThrowsTooLarge() throws {
        let identity = try AgeCrypto.generateIdentity()
        let recipient = try AgeCrypto.recipient(fromIdentity: identity)
        let encrypted = try AgeCrypto.encrypt(plain, recipients: [recipient])

        XCTAssertThrowsError(try AgeCrypto.decrypt(encrypted, identities: [identity], maxSize: plain.count - 1)) {
            XCTAssertEqual($0 as? AgeCryptoError, .tooLarge)
        }
    }

    func testEmptyRecipientsThrowsNoRecipients() {
        XCTAssertThrowsError(try AgeCrypto.encrypt(plain, recipients: [])) {
            XCTAssertEqual($0 as? AgeCryptoError, .noRecipients)
        }
    }

    func testInvalidRecipientThrowsFailed() {
        XCTAssertThrowsError(try AgeCrypto.encrypt(plain, recipients: ["not-a-valid-recipient"])) {
            guard case .failed = $0 as? AgeCryptoError else {
                return XCTFail("expected AgeCryptoError.failed, got \($0)")
            }
        }
    }
}
