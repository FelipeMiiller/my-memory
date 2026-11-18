package graphview

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVisNetwork_ProvenanceHash(t *testing.T) {
	if len(VisNetworkAsset) == 0 {
		t.Fatal("VisNetworkAsset embutido está vazio")
	}

	provenancePath := filepath.Join("assets", "PROVENANCE.md")
	data, err := os.ReadFile(provenancePath)
	if err != nil {
		t.Fatalf("falha ao ler %s: %v", provenancePath, err)
	}

	// Extrair hash gravado em PROVENANCE.md
	var recordedHash string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "SHA-256") {
			parts := strings.Split(line, "`")
			if len(parts) >= 2 {
				recordedHash = strings.TrimSpace(parts[1])
				break
			}
		}
	}
	if recordedHash == "" {
		t.Fatalf("não foi possível encontrar SHA-256 em %s", provenancePath)
	}

	sum := sha256.Sum256(VisNetworkAsset)
	computedHash := hex.EncodeToString(sum[:])

	if !strings.EqualFold(computedHash, recordedHash) {
		t.Fatalf("hash de vis-network.min.js divergiu!\nCalculado: %s\nGravado:   %s", computedHash, recordedHash)
	}
}
