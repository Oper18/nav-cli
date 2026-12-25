package services

import (
	"testing"

	"github.com/Oper18/nav-cli/config"
)

func TestApplyInitSavesQdrantHost(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := PrepareInit(); err != nil {
		t.Fatal(err)
	}

	if _, err := ApplyInit(InitOptions{QdrantHost: "qdrant.internal"}); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Qdrant.Host != "qdrant.internal" || cfg.Qdrant.Port != 6334 {
		t.Errorf("qdrant = %s:%d, want qdrant.internal:6334", cfg.Qdrant.Host, cfg.Qdrant.Port)
	}
}
