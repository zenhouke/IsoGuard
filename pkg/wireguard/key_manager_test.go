package wireguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestNewKeyManager(t *testing.T) {
	// 测试用例
	tests := []struct {
		name      string
		keyDir    string
		wantError bool
	}{
		{
			name:      "valid directory",
			keyDir:    "/tmp/test_keys",
			wantError: false,
		},
		{
			name:      "empty directory path",
			keyDir:    "",
			wantError: false, // 应该使用默认路径
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理
			if tt.keyDir != "" {
				defer os.RemoveAll(tt.keyDir)
			}

			km, err := NewKeyManager(tt.keyDir)
			if (err != nil) != tt.wantError {
				t.Errorf("NewKeyManager() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError && km == nil {
				t.Error("NewKeyManager() returned nil manager")
			}
		})
	}
}

func TestKeyManager_GenerateKeyPair(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_generate")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_generate")

	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	// 验证密钥对不为空
	if keyPair == nil {
		t.Fatal("GenerateKeyPair() returned nil key pair")
	}

	if keyPair.PrivateKey == nil {
		t.Error("GenerateKeyPair() returned nil private key")
	}

	if keyPair.PublicKey == nil {
		t.Error("GenerateKeyPair() returned nil public key")
	}

	// 验证密钥长度
	if len(keyPair.PrivateKey.KeyString) == 0 {
		t.Error("Private key string is empty")
	}

	if len(keyPair.PublicKey.KeyString) == 0 {
		t.Error("Public key string is empty")
	}

	// 验证密钥格式（Base64编码）
	if !isValidBase64Key(keyPair.PrivateKey.KeyString) {
		t.Error("Private key is not valid Base64")
	}

	if !isValidBase64Key(keyPair.PublicKey.KeyString) {
		t.Error("Public key is not valid Base64")
	}

	// 验证公钥可以从私钥推导
	derivedPublic, err := km.DerivePublicKey(keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("DerivePublicKey() failed: %v", err)
	}

	if derivedPublic.KeyString != keyPair.PublicKey.KeyString {
		t.Error("Derived public key does not match generated public key")
	}
}

func TestKeyManager_GeneratePrivateKey(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_private")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_private")

	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey() failed: %v", err)
	}

	if privateKey == nil {
		t.Fatal("GeneratePrivateKey() returned nil")
	}

	if len(privateKey.KeyString) == 0 {
		t.Error("Private key string is empty")
	}

	if !isValidBase64Key(privateKey.KeyString) {
		t.Error("Private key is not valid Base64")
	}
}

func TestKeyManager_DerivePublicKey(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_derive")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_derive")

	// 生成私钥
	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey() failed: %v", err)
	}

	// 推导公钥
	publicKey, err := km.DerivePublicKey(privateKey)
	if err != nil {
		t.Fatalf("DerivePublicKey() failed: %v", err)
	}

	if publicKey == nil {
		t.Fatal("DerivePublicKey() returned nil")
	}

	if len(publicKey.KeyString) == 0 {
		t.Error("Public key string is empty")
	}

	if !isValidBase64Key(publicKey.KeyString) {
		t.Error("Public key is not valid Base64")
	}

	// 测试无效私钥
	invalidPrivateKey := &PrivateKey{KeyString: "invalid_key"}
	_, err = km.DerivePublicKey(invalidPrivateKey)
	if err == nil {
		t.Error("DerivePublicKey() should fail with invalid private key")
	}
}

func TestKeyManager_ValidateKeys(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_validate")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_validate")

	// 生成有效密钥对进行测试
	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	// 测试有效私钥
	err = km.ValidatePrivateKey(keyPair.PrivateKey.KeyString)
	if err != nil {
		t.Errorf("ValidatePrivateKey() failed for valid key: %v", err)
	}

	// 测试有效公钥
	err = km.ValidatePublicKey(keyPair.PublicKey.KeyString)
	if err != nil {
		t.Errorf("ValidatePublicKey() failed for valid key: %v", err)
	}

	// 测试无效密钥
	invalidKeys := []string{
		"",
		"invalid_key",
		"not_base64_!@#$%",
		"dG9vX3Nob3J0",           // too short
		strings.Repeat("a", 100), // too long
	}

	for _, invalidKey := range invalidKeys {
		err = km.ValidatePrivateKey(invalidKey)
		if err == nil {
			t.Errorf("ValidatePrivateKey() should fail for invalid key: %s", invalidKey)
		}

		err = km.ValidatePublicKey(invalidKey)
		if err == nil {
			t.Errorf("ValidatePublicKey() should fail for invalid key: %s", invalidKey)
		}
	}
}

func TestKeyManager_ParseKeys(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_parse")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_parse")

	// 生成有效密钥对进行测试
	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	// 测试解析私钥
	parsedPrivateKey, err := km.ParsePrivateKey(keyPair.PrivateKey.KeyString)
	if err != nil {
		t.Errorf("ParsePrivateKey() failed: %v", err)
	}

	if parsedPrivateKey.KeyString != keyPair.PrivateKey.KeyString {
		t.Error("Parsed private key does not match original")
	}

	// 测试解析公钥
	parsedPublicKey, err := km.ParsePublicKey(keyPair.PublicKey.KeyString)
	if err != nil {
		t.Errorf("ParsePublicKey() failed: %v", err)
	}

	if parsedPublicKey.KeyString != keyPair.PublicKey.KeyString {
		t.Error("Parsed public key does not match original")
	}

	// 测试解析无效密钥
	_, err = km.ParsePrivateKey("invalid_key")
	if err == nil {
		t.Error("ParsePrivateKey() should fail for invalid key")
	}

	_, err = km.ParsePublicKey("invalid_key")
	if err == nil {
		t.Error("ParsePublicKey() should fail for invalid key")
	}
}

func TestKeyManager_StoreAndLoadKeyPair(t *testing.T) {
	keyDir := "/tmp/test_keys_store"
	km, err := NewKeyManager(keyDir)
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll(keyDir)

	// 生成密钥对
	originalKeyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	// 存储密钥对
	keyName := "test_keypair"
	err = km.StoreKeyPair(keyName, originalKeyPair)
	if err != nil {
		t.Fatalf("StoreKeyPair() failed: %v", err)
	}

	// 验证文件已创建
	privateKeyPath := filepath.Join(keyDir, keyName+"_private.key")
	publicKeyPath := filepath.Join(keyDir, keyName+"_public.key")

	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		t.Error("Private key file was not created")
	}

	if _, err := os.Stat(publicKeyPath); os.IsNotExist(err) {
		t.Error("Public key file was not created")
	}

	// 加载密钥对
	loadedKeyPair, err := km.LoadKeyPair(keyName)
	if err != nil {
		t.Fatalf("LoadKeyPair() failed: %v", err)
	}

	// 验证加载的密钥对与原始密钥对匹配
	if loadedKeyPair.PrivateKey.KeyString != originalKeyPair.PrivateKey.KeyString {
		t.Error("Loaded private key does not match original")
	}

	if loadedKeyPair.PublicKey.KeyString != originalKeyPair.PublicKey.KeyString {
		t.Error("Loaded public key does not match original")
	}

	// 测试加载不存在的密钥对
	_, err = km.LoadKeyPair("nonexistent")
	if err == nil {
		t.Error("LoadKeyPair() should fail for nonexistent key pair")
	}

	// 删除密钥对
	err = km.DeleteKeyPair(keyName)
	if err != nil {
		t.Fatalf("DeleteKeyPair() failed: %v", err)
	}

	// 验证文件已删除
	if _, err := os.Stat(privateKeyPath); !os.IsNotExist(err) {
		t.Error("Private key file was not deleted")
	}

	if _, err := os.Stat(publicKeyPath); !os.IsNotExist(err) {
		t.Error("Public key file was not deleted")
	}

	// 再次尝试加载应该失败
	_, err = km.LoadKeyPair(keyName)
	if err == nil {
		t.Error("LoadKeyPair() should fail after deletion")
	}
}

func TestKeyManager_EdgeCases(t *testing.T) {
	keyDir := "/tmp/test_keys_edge"
	km, err := NewKeyManager(keyDir)
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll(keyDir)

	// 测试存储空名称密钥对
	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	err = km.StoreKeyPair("", keyPair)
	if err == nil {
		t.Error("StoreKeyPair() should fail with empty name")
	}

	// 测试删除不存在的密钥对
	err = km.DeleteKeyPair("nonexistent")
	if err == nil {
		t.Error("DeleteKeyPair() should fail for nonexistent key pair")
	}

	// 测试多次生成密钥对的唯一性
	keyPairs := make([]*KeyPair, 5)
	for i := 0; i < 5; i++ {
		keyPairs[i], err = km.GenerateKeyPair()
		if err != nil {
			t.Fatalf("GenerateKeyPair() failed on iteration %d: %v", i, err)
		}
	}

	// 验证所有密钥对都是唯一的
	for i := 0; i < len(keyPairs); i++ {
		for j := i + 1; j < len(keyPairs); j++ {
			if keyPairs[i].PrivateKey.KeyString == keyPairs[j].PrivateKey.KeyString {
				t.Errorf("Generated duplicate private keys at indices %d and %d", i, j)
			}
			if keyPairs[i].PublicKey.KeyString == keyPairs[j].PublicKey.KeyString {
				t.Errorf("Generated duplicate public keys at indices %d and %d", i, j)
			}
		}
	}
}

func TestKeyManager_Concurrent(t *testing.T) {
	km, err := NewKeyManager("/tmp/test_keys_concurrent")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_concurrent")

	// 并发生成密钥对
	const numGoroutines = 10
	results := make(chan *KeyPair, numGoroutines)
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			keyPair, err := km.GenerateKeyPair()
			if err != nil {
				errors <- err
				return
			}
			results <- keyPair
		}()
	}

	// 收集结果
	var keyPairs []*KeyPair
	for i := 0; i < numGoroutines; i++ {
		select {
		case keyPair := <-results:
			keyPairs = append(keyPairs, keyPair)
		case err := <-errors:
			t.Errorf("Concurrent key generation failed: %v", err)
		}
	}

	// 验证所有密钥对都是唯一的
	for i := 0; i < len(keyPairs); i++ {
		for j := i + 1; j < len(keyPairs); j++ {
			if keyPairs[i].PrivateKey.KeyString == keyPairs[j].PrivateKey.KeyString {
				t.Error("Generated duplicate private keys")
			}
			if keyPairs[i].PublicKey.KeyString == keyPairs[j].PublicKey.KeyString {
				t.Error("Generated duplicate public keys")
			}
		}
	}
}

// 辅助函数
func isValidBase64Key(key string) bool {
	if len(key) == 0 {
		return false
	}

	// WireGuard密钥应该是44个字符的Base64编码
	if len(key) != 44 {
		return false
	}

	// 尝试解析为WireGuard密钥
	_, err := wgtypes.ParseKey(key)
	return err == nil
}

// 基准测试
func BenchmarkKeyManager_GenerateKeyPair(b *testing.B) {
	km, err := NewKeyManager("/tmp/test_keys_bench")
	if err != nil {
		b.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_bench")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := km.GenerateKeyPair()
		if err != nil {
			b.Fatalf("GenerateKeyPair() failed: %v", err)
		}
	}
}

func BenchmarkKeyManager_ValidatePrivateKey(b *testing.B) {
	km, err := NewKeyManager("/tmp/test_keys_bench_validate")
	if err != nil {
		b.Fatalf("Failed to create key manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_keys_bench_validate")

	// 生成测试密钥
	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		b.Fatalf("GenerateKeyPair() failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := km.ValidatePrivateKey(keyPair.PrivateKey.KeyString)
		if err != nil {
			b.Fatalf("ValidatePrivateKey() failed: %v", err)
		}
	}
}
