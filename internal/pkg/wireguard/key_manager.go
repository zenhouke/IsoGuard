//go:build linux

package wireguard

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
	"golang.org/x/crypto/curve25519"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type keyManager struct {
	keyDir string
	cache  *cache.Cache
	mu     sync.RWMutex
}

func NewKeyManager(keyDir string) (KeyManager, error) {
	if keyDir != "" {
		if err := os.MkdirAll(keyDir, 0700); err != nil {
			return nil, fmt.Errorf("failed to create key directory: %w", err)
		}
	}
	return &keyManager{
		keyDir: keyDir,
		cache:  cache.New(1*time.Hour, 10*time.Minute),
	}, nil
}
func (km *keyManager) GenerateKeyPair() (*KeyPair, error) {
	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}
	publicKey, err := km.DerivePublicKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}
	return &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		CreatedAt:  time.Now(),
	}, nil
}
func (km *keyManager) GeneratePrivateKey() (*PrivateKey, error) {
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}
	return &PrivateKey{
		Key:       key,
		KeyString: key.String(),
	}, nil
}
func (km *keyManager) DerivePublicKey(privateKey *PrivateKey) (*PublicKey, error) {
	if privateKey == nil {
		return nil, fmt.Errorf("private key cannot be nil")
	}
	if !IsValidKeyFormat(privateKey.KeyString) {
		return nil, fmt.Errorf("invalid private key format")
	}
	wgKey, err := wgtypes.ParseKey(privateKey.KeyString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	publicKey := wgKey.PublicKey()
	return &PublicKey{
		Key:       publicKey,
		KeyString: publicKey.String(),
	}, nil
}
func (km *keyManager) ValidatePrivateKey(key string) error {
	if key == "" {
		return fmt.Errorf("private key cannot be empty")
	}
	_, err := km.ParsePrivateKey(key)
	return err
}
func (km *keyManager) ValidatePublicKey(key string) error {
	if key == "" {
		return fmt.Errorf("public key cannot be empty")
	}
	_, err := km.ParsePublicKey(key)
	return err
}
func (km *keyManager) ParsePrivateKey(key string) (*PrivateKey, error) {
	if key == "" {
		return nil, fmt.Errorf("private key cannot be empty")
	}
	wgKey, err := wgtypes.ParseKey(key)
	if err != nil {
		return nil, fmt.Errorf("invalid private key format: %w", err)
	}
	return &PrivateKey{
		Key:       wgKey,
		KeyString: key,
	}, nil
}
func (km *keyManager) ParsePublicKey(key string) (*PublicKey, error) {
	if key == "" {
		return nil, fmt.Errorf("public key cannot be empty")
	}
	wgKey, err := wgtypes.ParseKey(key)
	if err != nil {
		return nil, fmt.Errorf("invalid public key format: %w", err)
	}
	return &PublicKey{
		Key:       wgKey,
		KeyString: key,
	}, nil
}
func (km *keyManager) StoreKeyPair(name string, keyPair *KeyPair) error {
	if km.keyDir == "" {
		return fmt.Errorf("key directory not configured")
	}
	if name == "" {
		return fmt.Errorf("key pair name cannot be empty")
	}
	if keyPair == nil {
		return fmt.Errorf("key pair cannot be nil")
	}
	if keyPair.PrivateKey == nil || keyPair.PublicKey == nil {
		return fmt.Errorf("private key and public key cannot be nil")
	}
	km.mu.Lock()
	defer km.mu.Unlock()
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))
	if err := km.writeKeyFile(privateKeyPath, keyPair.PrivateKey.KeyString, 0600); err != nil {
		return fmt.Errorf("failed to store private key: %w", err)
	}
	if err := km.writeKeyFile(publicKeyPath, keyPair.PublicKey.KeyString, 0644); err != nil {
		os.Remove(privateKeyPath)
		return fmt.Errorf("failed to store public key: %w", err)
	}
	km.cache.Set(name, keyPair, cache.DefaultExpiration)
	return nil
}
func (km *keyManager) LoadKeyPair(name string) (*KeyPair, error) {
	if km.keyDir == "" {
		return nil, fmt.Errorf("key directory not configured")
	}
	if cached, found := km.cache.Get(name); found {
		if keyPair, ok := cached.(*KeyPair); ok {
			return keyPair, nil
		}
	}
	km.mu.RLock()
	defer km.mu.RUnlock()
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))
	privateKeyData, err := km.readKeyFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}
	publicKeyData, err := km.readKeyFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}
	privateKey, err := km.ParsePrivateKey(privateKeyData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	publicKey, err := km.ParsePublicKey(publicKeyData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	keyPair := &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		CreatedAt:  time.Now(),
	}
	km.cache.Set(name, keyPair, cache.DefaultExpiration)
	return keyPair, nil
}
func (km *keyManager) DeleteKeyPair(name string) error {
	if km.keyDir == "" {
		return fmt.Errorf("key directory not configured")
	}
	if name == "" {
		return fmt.Errorf("key pair name cannot be empty")
	}
	km.mu.Lock()
	defer km.mu.Unlock()
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))
	_, privErr := os.Stat(privateKeyPath)
	_, pubErr := os.Stat(publicKeyPath)
	if os.IsNotExist(privErr) && os.IsNotExist(pubErr) {
		return fmt.Errorf("key pair %s not found", name)
	}
	if !os.IsNotExist(privErr) {
		if err := os.Remove(privateKeyPath); err != nil {
			return fmt.Errorf("failed to delete private key file: %w", err)
		}
	}
	if !os.IsNotExist(pubErr) {
		if err := os.Remove(publicKeyPath); err != nil {
			return fmt.Errorf("failed to delete public key file: %w", err)
		}
	}
	km.cache.Delete(name)
	return nil
}
func (km *keyManager) writeKeyFile(path, content string, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return fmt.Errorf("failed to write key file: %w", err)
	}
	return nil
}
func (km *keyManager) readKeyFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read key file: %w", err)
	}
	content := string(data)
	if len(content) > 0 && content[len(content)-1] == '\n' {
		content = content[:len(content)-1]
	}
	return content, nil
}
func GeneratePresharedKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("failed to generate preshared key: %w", err)
	}
	return base64.StdEncoding.EncodeToString(key), nil
}
func ValidatePresharedKey(key string) error {
	if key == "" {
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return fmt.Errorf("invalid preshared key format: %w", err)
	}
	if len(decoded) != 32 {
		return fmt.Errorf("preshared key must be 32 bytes, got %d", len(decoded))
	}
	return nil
}
func KeyExchange(clientPrivateKey, serverPublicKey string) ([]byte, error) {
	clientKey, err := wgtypes.ParseKey(clientPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid client private key: %w", err)
	}
	serverKey, err := wgtypes.ParseKey(serverPublicKey)
	if err != nil {
		return nil, fmt.Errorf("invalid server public key: %w", err)
	}
	shared, err := curve25519.X25519(clientKey[:], serverKey[:])
	if err != nil {
		return nil, fmt.Errorf("x25519 key exchange failed: %w", err)
	}
	if len(shared) != 32 {
		return nil, fmt.Errorf("unexpected shared key length: %d", len(shared))
	}
	return shared, nil
}
func IsValidKeyFormat(key string) bool {
	if key == "" {
		return false
	}
	if len(key) != 44 {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return false
	}
	return len(decoded) == 32
}
func (km *keyManager) RotateKeyPair(name string) (*KeyPair, error) {
	newKeyPair, err := km.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate new key pair: %w", err)
	}
	if oldKeyPair, err := km.LoadKeyPair(name); err == nil {
		backupName := fmt.Sprintf("%s.backup.%d", name, time.Now().Unix())
		if err := km.StoreKeyPair(backupName, oldKeyPair); err != nil {
			fmt.Printf("Warning: failed to backup old key pair: %v\n", err)
		}
	}
	if err := km.StoreKeyPair(name, newKeyPair); err != nil {
		return nil, fmt.Errorf("failed to store new key pair: %w", err)
	}
	return newKeyPair, nil
}
