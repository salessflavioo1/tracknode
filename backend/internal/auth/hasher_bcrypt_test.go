package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBcryptHasher(t *testing.T) {
	h := BcryptHasher{Cost: bcrypt.MinCost}
	hash, err := h.Hash("uma-senha-longa-1")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "uma-senha-longa-1" {
		t.Fatal("hash igual à senha")
	}
	if err := h.Verify(hash, "uma-senha-longa-1"); err != nil {
		t.Fatalf("senha certa recusada: %v", err)
	}
	if err := h.Verify(hash, "outra-senha-longa"); err == nil {
		t.Fatal("senha errada aceita")
	}
	if NewBcryptHasher().Cost < 12 {
		t.Fatal("custo de produção abaixo de 12")
	}
}
