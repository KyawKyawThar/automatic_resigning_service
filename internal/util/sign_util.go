package util

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// VerifySignature verifies the signature of the request data.
func VerifySignature(params map[string]interface{}, sign, publicKey string) (bool, error) {
	// Create the signature content string
	signatureContent := GetSignatureContent(params)

	// Decode the public key
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return false, errors.New("failed to decode public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false, err
	}

	// Decode the signature
	decodedSign, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false, err
	}

	// Hash the signature content
	hashed := sha256.Sum256([]byte(signatureContent))

	// Verify the signature
	err = rsa.VerifyPKCS1v15(pub.(*rsa.PublicKey), crypto.SHA256, hashed[:], decodedSign)
	if err != nil {
		return false, err
	}

	return true, nil
}

// GetSignatureContent creates the content string for signing.
func GetSignatureContent(params map[string]interface{}) string {
	if params == nil {
		return ""
	}

	// Remove empty values
	params = removeMapEmptyValue(params)

	// Get keys and sort them
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Create the content string
	var content strings.Builder
	for i, k := range keys {
		if i > 0 {
			content.WriteString("&")
		}
		content.WriteString(k)
		content.WriteString("=")
		content.WriteString(fmt.Sprintf("%v", params[k]))
	}

	return content.String()
}

// removeMapEmptyValue removes empty values from a map.
func removeMapEmptyValue(m map[string]interface{}) map[string]interface{} {
	for k, v := range m {
		if v == nil || v == "" {
			delete(m, k)
		}
	}
	return m
}

// SignData signs the given data with a private key.
func SignData(data string, privateKey *rsa.PrivateKey) (string, error) {
	hashed := sha256.Sum256([]byte(data))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// GenerateKeyPair generates a new RSA key pair.
func GenerateKeyPair() (*rsa.PrivateKey, string, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, "", err
	}

	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, "", err
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return privateKey, string(publicKeyPEM), nil
}

// SignRequest signs a request map.
func SignRequest(params map[string]interface{}, privateKey *rsa.PrivateKey) (string, error) {
	content := GetSignatureContent(params)
	return SignData(content, privateKey)
}
