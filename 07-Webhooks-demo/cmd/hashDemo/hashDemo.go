package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

/*
This file demonstrates the use of hash functions in Go to encode message for integrity checks
*/
func main() {
	// Secret that the hash generation is based on
	secret := []byte("the shared secret key here")

	// Message you plan to encode (for which you want to generate hash)
	message := []byte("the message to hash here")

	// Instantiate hash algorithm with secret
	hash := hmac.New(sha256.New, secret)
	fmt.Println("Initial hash: " + hex.EncodeToString(hash.Sum(nil)))

	// Hash actual message
	hash.Write(message)

	// Encode to hex
	fmt.Println("Hash after first message: " + hex.EncodeToString(hash.Sum(nil)))

	// For illustration: Continue encoding another message ...

	message = []byte("Another message")

	// Reinitialize if you want to create new initial message; comment if you want to chain the integrity to the previous message
	//hash = hmac.New(sha256.New, secret)

	// Hash actual message
	hash.Write(message)

	// Encode to hex
	fmt.Println("Hash after second message: " + hex.EncodeToString(hash.Sum(nil)))

	// For illustration: Encode message with base64 output (e.g., for mail attachments)
	base64.StdEncoding.EncodeToString(hash.Sum(nil))
}
