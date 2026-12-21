// Package crypto implements envdoc's file encryption, hashing and base64.
//
// Encrypted files are base64 text. Decoded, the current format is AES-256-GCM
// with a key derived by PBKDF2-HMAC-SHA256:
//
//	offset  size  field
//	0       7     magic "ENVDOC" + 0x00
//	7       1     format version (2)
//	8       4     PBKDF2 iterations (uint32, big endian)
//	12      16    salt
//	28      12    GCM nonce
//	40      ...   ciphertext || 16-byte GCM tag
//
// The header is authenticated too, so changing any byte of the file makes
// decryption fail.
//
// Files written before envdoc v1.1.0 have no header: 32-byte salt, 16-byte IV
// and AES-256-CBC ciphertext, with PBKDF2 at 10,000 iterations. They can still
// be decrypted, but are no longer written.
package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	keySize = 32 // AES-256

	magic         = "ENVDOC\x00"
	formatVersion = 2
	saltSize      = 16
	nonceSize     = 12
	tagSize       = 16
	headerSize    = len(magic) + 1 + 4 + saltSize + nonceSize

	defaultIterations = 600_000 // OWASP's figure for PBKDF2-HMAC-SHA256
	minIterations     = 100_000
	maxIterations     = 10_000_000 // so a hostile file can't force endless work

	legacySaltSize   = 32
	legacyIterations = 10_000
)

// iterations is the count used for new files; tests lower it for speed
var iterations = defaultIterations

// ErrDecrypt means the password is wrong or the file was changed
var ErrDecrypt = errors.New("wrong password, or the file was modified")

// Encrypt encrypts data with password and returns base64 text
func Encrypt(data []byte, password string) (string, error) {
	header := make([]byte, headerSize)
	off := copy(header, magic)
	header[off] = formatVersion
	off++
	binary.BigEndian.PutUint32(header[off:], uint32(iterations))
	off += 4
	if _, err := io.ReadFull(rand.Reader, header[off:]); err != nil {
		return "", fmt.Errorf("failed to generate salt and nonce: %w", err)
	}

	gcm, err := newGCM(password, header[off:off+saltSize], iterations)
	if err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, header[off+saltSize:], data, header)
	return base64.StdEncoding.EncodeToString(append(header, sealed...)), nil
}

// Decrypt decrypts text written by Encrypt, or by envdoc before v1.1.0
func Decrypt(encryptedData, password string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode data: %w", err)
	}
	if !hasHeader(data) {
		return decryptLegacy(data, password)
	}

	if len(data) < headerSize+tagSize {
		return nil, fmt.Errorf("encrypted data is too short")
	}
	off := len(magic)
	if v := data[off]; v != formatVersion {
		return nil, fmt.Errorf("unsupported encrypted file version %d (update envdoc)", v)
	}
	off++
	iter := binary.BigEndian.Uint32(data[off:])
	off += 4
	if iter < minIterations || iter > maxIterations {
		return nil, fmt.Errorf("unsupported iteration count %d", iter)
	}

	gcm, err := newGCM(password, data[off:off+saltSize], int(iter))
	if err != nil {
		return nil, err
	}
	plaintext, err := gcm.Open(nil, data[off+saltSize:headerSize], data[headerSize:], data[:headerSize])
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

// IsLegacy reports whether encrypted text is in the weaker format envdoc
// wrote before v1.1.0
func IsLegacy(encryptedData string) bool {
	data, err := base64.StdEncoding.DecodeString(encryptedData)
	return err == nil && !hasHeader(data)
}

func hasHeader(data []byte) bool { return bytes.HasPrefix(data, []byte(magic)) }

func newGCM(password string, salt []byte, iter int) (cipher.AEAD, error) {
	block, err := aes.NewCipher(pbkdf2.Key([]byte(password), salt, iter, keySize, sha256.New))
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}
	return gcm, nil
}

// decryptLegacy reads the format without a header. It has no integrity check:
// a wrong password usually shows up as invalid padding
func decryptLegacy(data []byte, password string) ([]byte, error) {
	const prefix = legacySaltSize + aes.BlockSize
	if len(data) < prefix+aes.BlockSize || (len(data)-prefix)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("not an envdoc encrypted file, or it is truncated")
	}
	key := pbkdf2.Key([]byte(password), data[:legacySaltSize], legacyIterations, keySize, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}
	plaintext := make([]byte, len(data)-prefix)
	cipher.NewCBCDecrypter(block, data[legacySaltSize:prefix]).CryptBlocks(plaintext, data[prefix:])

	unpadded, err := pkcs7Unpad(plaintext, aes.BlockSize)
	if err != nil {
		return nil, ErrDecrypt
	}
	return unpadded, nil
}

// HashSHA256 returns the SHA256 hash of data
func HashSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// pkcs7Unpad removes padding from data
func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("data is empty")
	}

	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("invalid padding")
	}

	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, fmt.Errorf("invalid padding")
		}
	}

	return data[:len(data)-padding], nil
}

// EncodeBase64 encodes data to base64
func EncodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// DecodeBase64 decodes data from base64
func DecodeBase64(encoded string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(encoded)
}

// GenerateRandomBytes generates random bytes of the specified length
//
//goland:noinspection GoUnusedExportedFunction
func GenerateRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	if _, err := io.ReadFull(rand.Reader, bytes); err != nil {
		return nil, err
	}
	return bytes, nil
}
