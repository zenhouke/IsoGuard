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
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// keyManager 密钥管理器实现
type keyManager struct {
	keyDir string
	cache  *cache.Cache
	mu     sync.RWMutex
}

// NewKeyManager 创建新的密钥管理器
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

// GenerateKeyPair 生成新的密钥对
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

// GeneratePrivateKey 生成新的私钥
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

// DerivePublicKey 从私钥派生公钥
func (km *keyManager) DerivePublicKey(privateKey *PrivateKey) (*PublicKey, error) {
	if privateKey == nil {
		return nil, fmt.Errorf("private key cannot be nil")
	}

	// 验证私钥格式
	if !IsValidKeyFormat(privateKey.KeyString) {
		return nil, fmt.Errorf("invalid private key format")
	}

	// 尝试解析私钥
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

// ValidatePrivateKey 验证私钥格式
func (km *keyManager) ValidatePrivateKey(key string) error {
	if key == "" {
		return fmt.Errorf("private key cannot be empty")
	}

	// 尝试解析私钥
	_, err := km.ParsePrivateKey(key)
	return err
}

// ValidatePublicKey 验证公钥格式
func (km *keyManager) ValidatePublicKey(key string) error {
	if key == "" {
		return fmt.Errorf("public key cannot be empty")
	}

	// 尝试解析公钥
	_, err := km.ParsePublicKey(key)
	return err
}

// ParsePrivateKey 解析私钥字符串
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

// ParsePublicKey 解析公钥字符串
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

// StoreKeyPair 存储密钥对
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

	// 构建密钥文件路径
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))

	// 存储私钥（权限600，仅所有者可读写）
	if err := km.writeKeyFile(privateKeyPath, keyPair.PrivateKey.KeyString, 0600); err != nil {
		return fmt.Errorf("failed to store private key: %w", err)
	}

	// 存储公钥（权限644，所有者可读写，其他人可读）
	if err := km.writeKeyFile(publicKeyPath, keyPair.PublicKey.KeyString, 0644); err != nil {
		// 如果公钥存储失败，删除已创建的私钥文件
		os.Remove(privateKeyPath)
		return fmt.Errorf("failed to store public key: %w", err)
	}

	// 更新缓存
	km.cache.Set(name, keyPair, cache.DefaultExpiration)

	return nil
}

// LoadKeyPair 从文件系统加载密钥对
func (km *keyManager) LoadKeyPair(name string) (*KeyPair, error) {
	if km.keyDir == "" {
		return nil, fmt.Errorf("key directory not configured")
	}

	// 先检查缓存
	if cached, found := km.cache.Get(name); found {
		if keyPair, ok := cached.(*KeyPair); ok {
			return keyPair, nil
		}
	}

	km.mu.RLock()
	defer km.mu.RUnlock()

	// 构建密钥文件路径
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))

	// 读取私钥
	privateKeyData, err := km.readKeyFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	// 读取公钥
	publicKeyData, err := km.readKeyFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}

	// 解析密钥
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
		CreatedAt:  time.Now(), // 可以从文件修改时间获取
	}

	// 更新缓存
	km.cache.Set(name, keyPair, cache.DefaultExpiration)

	return keyPair, nil
}

// DeleteKeyPair 删除密钥对
func (km *keyManager) DeleteKeyPair(name string) error {
	if km.keyDir == "" {
		return fmt.Errorf("key directory not configured")
	}

	if name == "" {
		return fmt.Errorf("key pair name cannot be empty")
	}

	km.mu.Lock()
	defer km.mu.Unlock()

	// 构建密钥文件路径
	privateKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_private.key", name))
	publicKeyPath := filepath.Join(km.keyDir, fmt.Sprintf("%s_public.key", name))

	// 检查文件是否存在
	_, privErr := os.Stat(privateKeyPath)
	_, pubErr := os.Stat(publicKeyPath)

	if os.IsNotExist(privErr) && os.IsNotExist(pubErr) {
		return fmt.Errorf("key pair %s not found", name)
	}

	// 删除私钥文件
	if !os.IsNotExist(privErr) {
		if err := os.Remove(privateKeyPath); err != nil {
			return fmt.Errorf("failed to delete private key file: %w", err)
		}
	}

	// 删除公钥文件
	if !os.IsNotExist(pubErr) {
		if err := os.Remove(publicKeyPath); err != nil {
			return fmt.Errorf("failed to delete public key file: %w", err)
		}
	}

	// 从缓存中删除
	km.cache.Delete(name)

	return nil
}

// writeKeyFile 写入密钥文件
func (km *keyManager) writeKeyFile(path, content string, perm os.FileMode) error {
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return fmt.Errorf("failed to write key file: %w", err)
	}

	return nil
}

// readKeyFile 读取密钥文件
func (km *keyManager) readKeyFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read key file: %w", err)
	}

	// 移除可能的换行符
	content := string(data)
	if len(content) > 0 && content[len(content)-1] == '\n' {
		content = content[:len(content)-1]
	}

	return content, nil
}

// GeneratePresharedKey 生成预共享密钥
func GeneratePresharedKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("failed to generate preshared key: %w", err)
	}

	return base64.StdEncoding.EncodeToString(key), nil
}

// ValidatePresharedKey 验证预共享密钥
func ValidatePresharedKey(key string) error {
	if key == "" {
		return nil // 预共享密钥是可选的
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

// KeyExchange 密钥交换助手函数
// 注意：这是一个示例实现，实际的WireGuard密钥交换由内核模块使用Curve25519算法处理
// 在生产环境中不应使用此函数进行实际的密钥交换
func KeyExchange(clientPrivateKey, serverPublicKey string) ([]byte, error) {
	clientKey, err := wgtypes.ParseKey(clientPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid client private key: %w", err)
	}

	serverKey, err := wgtypes.ParseKey(serverPublicKey)
	if err != nil {
		return nil, fmt.Errorf("invalid server public key: %w", err)
	}

	// 警告：这里只是一个简单的示例实现
	// 实际的WireGuard使用Curve25519进行ECDH密钥交换
	// 此函数仅用于演示目的，不应在生产环境中使用
	shared := make([]byte, 32)

	// 使用更安全的方式组合密钥（仍然只是示例）
	for i := 0; i < 32; i++ {
		shared[i] = clientKey[i] ^ serverKey[i]
	}

	return shared, nil
}

// IsValidKeyFormat 检查密钥格式是否有效
func IsValidKeyFormat(key string) bool {
	if key == "" {
		return false
	}

	// WireGuard密钥是Base64编码的32字节密钥
	if len(key) != 44 {
		return false
	}

	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return false
	}

	return len(decoded) == 32
}

// RotateKeyPair 轮换密钥对
func (km *keyManager) RotateKeyPair(name string) (*KeyPair, error) {
	// 生成新的密钥对
	newKeyPair, err := km.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate new key pair: %w", err)
	}

	// 备份旧密钥对（如果存在）
	if oldKeyPair, err := km.LoadKeyPair(name); err == nil {
		backupName := fmt.Sprintf("%s.backup.%d", name, time.Now().Unix())
		if err := km.StoreKeyPair(backupName, oldKeyPair); err != nil {
			// 记录警告但不阻止轮换
			fmt.Printf("Warning: failed to backup old key pair: %v\n", err)
		}
	}

	// 存储新密钥对
	if err := km.StoreKeyPair(name, newKeyPair); err != nil {
		return nil, fmt.Errorf("failed to store new key pair: %w", err)
	}

	return newKeyPair, nil
}
