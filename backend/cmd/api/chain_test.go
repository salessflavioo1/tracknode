package main

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
)

type fakeChainID struct {
	id  *big.Int
	err error
}

func (f fakeChainID) ChainID(context.Context) (*big.Int, error) { return f.id, f.err }

func TestCheckChainID(t *testing.T) {
	tests := []struct {
		name    string
		reader  fakeChainID
		want    int64
		wantErr string
	}{
		{"mesma rede", fakeChainID{id: big.NewInt(11155111)}, 11155111, ""},
		{"RPC da mainnet com configuração de Sepolia", fakeChainID{id: big.NewInt(1)}, 11155111, "rede 1"},
		{"RPC fora do ar não impede a partida", fakeChainID{err: errors.New("connection refused")}, 1, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := checkChainID(context.Background(), tc.reader, tc.want)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("erro = %v, quero conter %q", err, tc.wantErr)
			}
		})
	}
}
