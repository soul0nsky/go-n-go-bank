// Команда genkeys генерирует PGP-пару для шифрования данных карт и сохраняет её
// в файлы (по умолчанию ./secrets/private.asc и ./secrets/public.asc).
//
// Запуск: go run ./scripts/genkeys
// Пути и парольную фразу можно переопределить через env (PGP_PRIVATE_KEY_PATH,
// PGP_PUBLIC_KEY_PATH, PGP_PASSPHRASE).
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
	"github.com/ProtonMail/gopenpgp/v2/helper"
)

func main() {
	privPath := envOr("PGP_PRIVATE_KEY_PATH", "./secrets/private.asc")
	pubPath := envOr("PGP_PUBLIC_KEY_PATH", "./secrets/public.asc")
	passphrase := os.Getenv("PGP_PASSPHRASE")

	armoredPriv, err := helper.GenerateKey("go-n-go-bank", "bank@local", []byte(passphrase), "x25519", 0)
	if err != nil {
		log.Fatalf("генерация ключа: %v", err)
	}
	key, err := crypto.NewKeyFromArmored(armoredPriv)
	if err != nil {
		log.Fatalf("разбор приватного ключа: %v", err)
	}
	armoredPub, err := key.GetArmoredPublicKey()
	if err != nil {
		log.Fatalf("извлечение публичного ключа: %v", err)
	}

	writeKey(privPath, armoredPriv, 0o600)
	writeKey(pubPath, armoredPub, 0o644)
	log.Printf("PGP-пара записана: %s, %s", privPath, pubPath)
}

func writeKey(path, data string, perm os.FileMode) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatalf("создание каталога для %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(data), perm); err != nil {
		log.Fatalf("запись %s: %v", path, err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
