package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"net/http/httptest"
	"testing"
)

func testPublicKey(seedByte byte) string {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = seedByte
	}
	return hex.EncodeToString(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey))
}

func TestStringToPublicKey(t *testing.T) {
	encoded := testPublicKey(1)
	key, err := stringToPublicKey(encoded)
	if err != nil || len(key) != ed25519.PublicKeySize {
		t.Fatalf("stringToPublicKey(valid) = (%v, %v)", key, err)
	}
	if _, err := stringToPublicKey("not-hex"); err == nil {
		t.Error("stringToPublicKey accepted invalid key format")
	}
}

func TestPublicKeyHandler(t *testing.T) {
	handler := NewPublicKeyHandler()
	defaultKey, managerKey := testPublicKey(1), testPublicKey(2)

	if err := handler.SetDefaultPublicKeys([]string{defaultKey}); err != nil {
		t.Fatalf("SetDefaultPublicKeys() error = %v", err)
	}
	if err := handler.SetPublicKey("manager", managerKey); err != nil {
		t.Fatalf("SetPublicKey() error = %v", err)
	}
	if err := handler.SetPublicKey("", managerKey); err == nil {
		t.Error("SetPublicKey() accepted an empty manager name")
	}
	if err := handler.SetPublicKey("invalid", "not-hex"); err == nil {
		t.Error("SetPublicKey() accepted an invalid key")
	}
	if err := handler.SetDefaultPublicKeys([]string{"invalid"}); err == nil {
		t.Error("SetDefaultPublicKeys() accepted an invalid key")
	}

	request := httptest.NewRequest("GET", "/keys", nil)
	if got := handler.GetPublicKeys(request); len(got) != 0 {
		t.Errorf("GetPublicKeys(no manager) returned %d keys, want none after invalid defaults", len(got))
	}
	if err := handler.SetDefaultPublicKeys([]string{defaultKey}); err != nil {
		t.Fatal(err)
	}

	request = httptest.NewRequest("GET", "/keys?manager=manager", nil)
	if got := handler.GetPublicKeys(request); len(got) != 2 {
		t.Errorf("GetPublicKeys(known manager) returned %d keys, want 2", len(got))
	}
	request = httptest.NewRequest("GET", "/keys?manager=missing", nil)
	if got := handler.GetPublicKeys(request); len(got) != 1 {
		t.Errorf("GetPublicKeys(unknown manager) returned %d keys, want defaults only", len(got))
	}
}
