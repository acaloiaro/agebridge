import AgeBridgeCore
import Foundation

public enum AgeCryptoError: Error, Equatable {
    case noIdentityMatch
    case tooLarge
    case noRecipients
    case noIdentities
    case failed(String)
}

public enum AgeCrypto {
    private static let noIdentityMatchMessage = "no identity matched any of the recipients"
    private static let tooLargeMessage = "decrypted data exceeds the size limit"
    private static let noRecipientsMessage = "no recipients"
    private static let noIdentitiesMessage = "no identities"

    public static func generateIdentity() throws -> String {
        var error: NSError?
        let identity = AgebridgeGenerateIdentity(&error)
        try throwIfFailed(error)
        return identity
    }

    public static func recipient(fromIdentity identity: String) throws -> String {
        var error: NSError?
        let recipient = AgebridgeRecipientFromIdentity(identity, &error)
        try throwIfFailed(error)
        return recipient
    }

    public static func isPostQuantumRecipient(_ recipient: String) -> Bool {
        AgebridgeIsPostQuantumRecipient(recipient)
    }

    public static func isValidRecipient(_ recipient: String) -> Bool {
        AgebridgeIsValidRecipient(recipient)
    }

    public static func isLegacyIdentity(_ identity: String) -> Bool {
        AgebridgeIsLegacyIdentity(identity)
    }

    public static func encrypt(_ plain: Data, recipients: [String]) throws -> Data {
        var error: NSError?
        let encrypted = AgebridgeEncrypt(plain, recipients.joined(separator: "\n"), &error)
        try throwIfFailed(error)
        guard let encrypted else {
            throw AgeCryptoError.failed("encryption returned no data")
        }
        return encrypted
    }

    public static func decrypt(_ ciphertext: Data, identities: [String], maxSize: Int) throws -> Data {
        var error: NSError?
        let decrypted = AgebridgeDecrypt(ciphertext, identities.joined(separator: "\n"), Int64(maxSize), &error)
        try throwIfFailed(error)
        guard let decrypted else {
            throw AgeCryptoError.failed("decryption returned no data")
        }
        return decrypted
    }

    private static func throwIfFailed(_ error: NSError?) throws {
        guard let error else {
            return
        }
        switch error.localizedDescription {
        case noIdentityMatchMessage:
            throw AgeCryptoError.noIdentityMatch
        case tooLargeMessage:
            throw AgeCryptoError.tooLarge
        case noRecipientsMessage:
            throw AgeCryptoError.noRecipients
        case noIdentitiesMessage:
            throw AgeCryptoError.noIdentities
        default:
            throw AgeCryptoError.failed(error.localizedDescription)
        }
    }
}
