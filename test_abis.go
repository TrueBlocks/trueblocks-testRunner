package main

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/colors"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
)

// The tests read per-address ABI files only from a fixed set committed in ./abis (one folder per
// chain), so results do not depend on what a machine has downloaded. See walk.TestAbisFolder in
// chifra for how chifra uses the TB_TEST_ABIS variables set here.
//
// Normal run: ./abis is copied into a fresh working folder under build/, and chifra reads from that
// copy. Tests that change ABI files change only the copy. Nothing is downloaded.
//
// Recording (TB_TEST_ABIS_RECORD=true): ./abis is emptied, the tests run against the regular ABI
// folder as they used to, and every per-address ABI file a test uses is copied into ./abis. Review
// the resulting diff before committing it.

func getTestAbisPath() string {
	return filepath.Join(getRepoRoot(), "dev-tools/testRunner/abis")
}

func isRecordingTestAbis() bool {
	return os.Getenv("TB_TEST_ABIS_RECORD") == "true"
}

func prepareTestAbis() error {
	snapshot := getTestAbisPath()

	if isRecordingTestAbis() {
		logger.Info(colors.Yellow + "Recording test ABIs into " + snapshot + colors.Off)
		if err := os.RemoveAll(snapshot); err != nil {
			return err
		}
		if err := file.EstablishFolder(snapshot); err != nil {
			return err
		}
		return os.Setenv("TB_TEST_ABIS", snapshot)
	}

	working := filepath.Join(getRepoRoot(), "build", "test_abis")
	if err := os.RemoveAll(working); err != nil {
		return err
	}
	if err := copyFolder(snapshot, working); err != nil {
		return err
	}
	return os.Setenv("TB_TEST_ABIS", working)
}

func copyFolder(src, dest string) error {
	if err := file.EstablishFolder(dest); err != nil {
		return err
	}
	if !file.FolderExists(src) {
		return nil
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return file.EstablishFolder(target)
		}
		_, err = file.Copy(target, path)
		return err
	})
}
