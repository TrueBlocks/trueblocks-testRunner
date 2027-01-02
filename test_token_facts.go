package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/tokenfacts"
)

// The tests use fixed token facts (#4249, #4254): old NFTs' kinds and the known rebasing tokens,
// kept in ./token_facts (one file per chain), so results don't depend on what earlier runs found.
// Each run copies them into a fresh folder under build/ and points TB_TEST_TOKEN_FACTS at it. In
// test mode chifra reads only that copy and never writes to it.

func getTestTokenFactsPath() string {
	return filepath.Join(getRepoRoot(), "dev-tools/testRunner/token_facts")
}

func prepareTestTokenFacts() error {
	working := filepath.Join(getRepoRoot(), "build", "test_token_facts")
	if err := os.RemoveAll(working); err != nil {
		return err
	}
	entries, err := os.ReadDir(getTestTokenFactsPath())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}
		src := filepath.Join(getTestTokenFactsPath(), entry.Name())
		// a file chifra can't read would silently give the tests no facts
		if _, _, err := tokenfacts.ReadText(src); err != nil {
			return err
		}
		dest := tokenfacts.TestTextPath(working, strings.TrimSuffix(entry.Name(), ".txt"))
		if err := file.EstablishFolder(filepath.Dir(dest)); err != nil {
			return err
		}
		if _, err := file.Copy(dest, src); err != nil {
			return err
		}
	}
	return os.Setenv("TB_TEST_TOKEN_FACTS", working)
}
