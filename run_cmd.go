package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/utils"
)

func (t *TestCase) CmdTest() (string, error) {
	_, goldFn, envFn, outputFn := t.GetOutputPaths("cmd")
	// tmpFn := goldFn + ".tmp"
	tmpFn := getTempFilePath(goldFn)
	// fmt.Println(tmpFn)
	defer func() {
		os.Remove(tmpFn)
	}()

	// Run in the working folder, so files the command writes (--output) land in working like
	// every other test output. Input files (--file) live in gold and are copied over first.
	working := t.WorkingPath
	if err := os.MkdirAll(working, 0755); err != nil {
		return "", err
	}
	t.copyInputFiles(filepath.Dir(goldFn), working)

	cmd := "cd " + working + " && "
	if file.FileExists(envFn) {
		lines := file.AsciiFileToLines(envFn)
		for _, line := range lines {
			if !strings.HasPrefix(line, "#") {
				cmd += strings.ReplaceAll(line, " ", "") + " "
			}
		}
	}
	cmd += "NO_COLOR=true "
	cmd += "TEST_MODE=true "
	cmd += "chifra "
	if t.Route != "chifra" && t.Tool != "chifra" {
		cmd += t.Route + " "
	}
	cmd += t.CmdOptions + " "
	cmd += ">" + tmpFn + " "
	cmd += "2>&1"
	utils.System(cmd)
	contents := file.AsciiFileToString(tmpFn)
	if file.FileExists(outputFn) {
		contents += strings.ReplaceAll(`----
Results in ./OUTPUT_NAME
`, "OUTPUT_NAME", filepath.Base(outputFn))
		contents += file.AsciiFileToString(outputFn)
	}
	contents = strings.Trim(contents, "\n\r")
	return contents, nil
}

// copyInputFiles copies the test's --file input from the gold folder into the working
// folder, so the command finds it by the same relative name it uses in gold.
func (t *TestCase) copyInputFiles(gold, working string) {
	for _, option := range t.OptionArray {
		if !strings.HasPrefix(option, "file=") {
			continue
		}
		name := strings.TrimPrefix(option, "file=")
		if name == "" || filepath.IsAbs(name) {
			continue
		}
		src := filepath.Join(gold, name)
		if file.FileExists(src) {
			_, _ = file.Copy(filepath.Join(working, name), src)
		}
	}
}
