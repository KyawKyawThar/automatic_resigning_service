package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/hex"
	"errors"
)

func GetRealString(encodingAesKey string, data string) string {
	// Handle empty data gracefully for dev environment
	if data == "" {
		return ""
	}

	// Handle empty encoding key gracefully for dev environment
	if encodingAesKey == "" {
		return data // Return data as-is if no encryption key
	}

	dataTmp, err := hex.DecodeString(data)
	if err != nil {
		// In dev mode, if hex decoding fails, return the original data
		// This allows for non-encrypted configuration values
		return data
	}

	var md5Str = Md5EncodeToString(encodingAesKey)
	rs, err := AesCBCPk7Decrypt(dataTmp, getAesKey(md5Str), getIv(md5Str))
	if err != nil {
		// In dev mode, if decryption fails, return the original data
		// This allows for non-encrypted configuration values
		return data
	}

	return rs
}

func Md5EncodeToString(s string) string {
	hexCode := md5.Sum([]byte(s))
	return hex.EncodeToString(hexCode[:])
}

// Aes cbc 解密, pkcs7 填充
func AesCBCPk7Decrypt(encryption, key []byte, iv []byte) (string, error) {
	if len(encryption) < 1 {
		return "", errors.New("encryption is empty")
	}
	if len(key) < 1 {
		return "", errors.New("key is empty")
	}
	if len(iv) < 1 {
		return "", errors.New("iv is empty")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// 加入判断条件防止 panic
	blockSize := block.BlockSize()
	if len(key) < blockSize {
		return "", errors.New("key too short")
	}
	if len(encryption)%blockSize != 0 {
		return "", errors.New("crypto/cipher: input not full blocks")
	}

	blockMode := cipher.NewCBCDecrypter(block, iv)
	origData := make([]byte, len(encryption))
	blockMode.CryptBlocks(origData, encryption)
	origData = PKCS7UnPadding(origData, blockSize)
	return string(origData), nil
}

func getAesKey(key string) []byte {
	if len(key) != 32 {
		panic("error secret key")
	}
	return []byte(key[2:7] + key[11:15] + key[18:25])
}

func getIv(key string) []byte {
	if len(key) != 32 {
		panic("error secret key")
	}
	return []byte(key[4:9] + key[16:23] + key[25:29])
}

// PKCS7 填充
func PKCS7UnPadding(plantText []byte, blockSize int) []byte {
	length := len(plantText)
	unpadding := int(plantText[length-1])

	resultLen := length - unpadding
	if resultLen < 0 {
		return []byte("")
	}
	return plantText[:(length - unpadding)]
}
