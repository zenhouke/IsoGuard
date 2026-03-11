package config

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

const privkeyFile = "privkey"

// KeyPair 保存客户端的 WireGuard 密钥对
type KeyPair struct {
	// WireGuard 私钥（base64 编码）
	PrivateKey string
	// 由私钥推导的公钥（base64 编码），注册时发送给服务端
	PublicKey string
}

// LoadOrGenerateKeyPair 加载已有密钥对，或在首次运行时生成新的密钥对。
//
// 密钥对持久化到 stateDir/privkey 文件（权限 0600）。
// 重连时始终使用相同密钥对，服务端据此实现幂等 IP 分配。
func LoadOrGenerateKeyPair(stateDir string) (*KeyPair, error) {
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return nil, fmt.Errorf("create state dir %q: %w", stateDir, err)
	}

	keyPath := filepath.Join(stateDir, privkeyFile)

	// 尝试加载已有私钥
	if data, err := os.ReadFile(keyPath); err == nil {
		privKeyStr := string(data)
		kp, err := parseKeyPair(privKeyStr)
		if err == nil {
			return kp, nil
		}
		// 文件损坏，重新生成
	}

	// 生成新密钥对
	privKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generate WireGuard private key: %w", err)
	}

	privKeyStr := privKey.String()

	// 持久化到文件（权限 0600，仅文件所有者可读）
	if err := os.WriteFile(keyPath, []byte(privKeyStr), 0600); err != nil {
		return nil, fmt.Errorf("save private key to %q: %w", keyPath, err)
	}

	return &KeyPair{
		PrivateKey: privKeyStr,
		PublicKey:  privKey.PublicKey().String(),
	}, nil
}

// parseKeyPair 从 base64 私钥字符串解析密钥对
func parseKeyPair(privKeyStr string) (*KeyPair, error) {
	key, err := wgtypes.ParseKey(privKeyStr)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	return &KeyPair{
		PrivateKey: key.String(),
		PublicKey:  key.PublicKey().String(),
	}, nil
}

// Fingerprint 返回公钥的 SHA-256 指纹（用于日志展示）
func (kp *KeyPair) Fingerprint() string {
	raw, err := base64.StdEncoding.DecodeString(kp.PublicKey)
	if err != nil {
		return "invalid"
	}
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%x", sum[:4]) // 前4字节，8字符十六进制
}
