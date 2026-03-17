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

type KeyPair struct {
	PrivateKey string

	PublicKey string
}

func LoadOrGenerateKeyPair(stateDir string) (*KeyPair, error) {
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return nil, fmt.Errorf("create state dir %q: %w", stateDir, err)
	}
	keyPath := filepath.Join(stateDir, privkeyFile)

	if data, err := os.ReadFile(keyPath); err == nil {
		privKeyStr := string(data)
		kp, err := parseKeyPair(privKeyStr)
		if err == nil {
			return kp, nil
		}
		return nil, fmt.Errorf("existing private key file %q is invalid: %w", keyPath, err)
	}

	privKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generate WireGuard private key: %w", err)
	}
	privKeyStr := privKey.String()

	if err := atomicWriteFile(keyPath, []byte(privKeyStr), 0600); err != nil {
		return nil, fmt.Errorf("save private key to %q: %w", keyPath, err)
	}
	return &KeyPair{
		PrivateKey: privKeyStr,
		PublicKey:  privKey.PublicKey().String(),
	}, nil
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-privkey-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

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

func (kp *KeyPair) Fingerprint() string {
	raw, err := base64.StdEncoding.DecodeString(kp.PublicKey)
	if err != nil {
		return "invalid"
	}
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%x", sum[:4])
}
