package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/config"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/names"
)

// A test may carry its own configuration files, kept under
// tests/custom_config/<path>/<tool>/<tool>_<filename>/. Before the test runs, each
// file there is copied into the mainnet config folder, after the file it replaces is
// saved beside it as <name>.testRunner.save. When the test ends, pass or fail, the
// saved file is put back (or the copy removed, if there was nothing to replace).
// If a .testRunner.save file is found before a test, an earlier run was stopped
// partway: the saved file is the user's own, so it is put back first.

const saveSuffix = ".testRunner.save"

func (t *TestCase) customConfigFolder() string {
	rel, _ := filepath.Rel(getWorkingPath(), t.WorkingPath)
	return filepath.Join(getRepoRoot(), "tests", "custom_config", rel, t.Tool+"_"+t.Filename)
}

// UseCustomConfig puts the test's own configuration files in place and returns the
// function that puts the user's files back. It returns a no-op if the test has none.
func (t *TestCase) UseCustomConfig() func() {
	folder := t.customConfigFolder()
	if !file.FolderExists(folder) {
		return func() {}
	}

	entries, err := os.ReadDir(folder)
	if err != nil {
		logger.Fatal("could not read", folder, err)
	}

	configFolder := config.MustGetPathToChainConfig("mainnet")
	restores := []func(){}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		restores = append(restores, swapIn(filepath.Join(folder, entry.Name()), filepath.Join(configFolder, entry.Name())))
	}
	names.ClearCustomNames()

	return func() {
		for i := len(restores) - 1; i >= 0; i-- {
			restores[i]()
		}
		names.ClearCustomNames()
	}
}

// swapIn copies src over dest after saving dest, and returns the function that undoes it.
func swapIn(src, dest string) func() {
	saveFn := dest + saveSuffix
	if file.FileExists(saveFn) {
		mustCopy(dest, saveFn)
		os.Remove(saveFn)
	}

	existed := file.FileExists(dest)
	if existed {
		mustCopy(saveFn, dest)
	}
	mustCopy(dest, src)

	return func() {
		if existed {
			mustCopy(dest, saveFn)
			os.Remove(saveFn)
		} else {
			os.Remove(dest)
		}
	}
}

func mustCopy(dest, src string) {
	if _, err := file.Copy(dest, src); err != nil {
		logger.Fatal("could not copy", src, "to", dest, err)
	}
}

// UseNameEnv sets the TB_NAME_* values of the test's .env file in this process, for
// the sdk run, which calls chifra in-process and so does not see the .env file the
// way the cmd run does. It returns the function that clears them.
func UseNameEnv(envFn string) func() {
	if !file.FileExists(envFn) {
		return func() {}
	}

	set := []string{}
	for _, line := range file.AsciiFileToLines(envFn) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || !strings.HasPrefix(key, "TB_NAME_") {
			continue
		}
		os.Setenv(key, strings.TrimSpace(value))
		set = append(set, key)
	}

	return func() {
		for _, key := range set {
			os.Unsetenv(key)
		}
	}
}
