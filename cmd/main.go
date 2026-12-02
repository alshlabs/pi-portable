// pi runs the Pi CLI with a portable Node.js, forwarding all arguments.
//
// pi is a standalone executable. Node.js and Pi live in $PI_PORTABLE_HOME, which
// defaults to a pi_home folder next to the executable:
//
//	$PI_PORTABLE_HOME/nodejs/bin/node                      (Windows: nodejs/node.exe)
//	$PI_PORTABLE_HOME/nodejs/lib/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js
//	                                                       (Windows: nodejs/node_modules/...)
//
// On first start, when $PI_PORTABLE_HOME/nodejs doesn't exist, pi installs Node.js and Pi there.
//
// `pi portable node ...` and `pi portable npm ...` run that Node.js and npm directly.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func main() {
	home, err := portableHome()
	if err != nil {
		fail(err)
	}
	nodeDir := filepath.Join(home, "nodejs")
	args := os.Args[1:]

	// `pi portable <node|npm> ...` runs the local node/npm directly
	portable := len(args) > 0 && args[0] == "portable"
	if portable && (len(args) < 2 || (args[1] != "node" && args[1] != "npm")) {
		fail(errors.New("usage: pi portable <node|npm> [args...]"))
	}

	if portable || (len(args) > 0 && args[0] == "update") {
		// These use the local node/npm first, including anything they start
		prependPath(nodeBinDir(nodeDir))
	}

	// First start: install Node.js and Pi, whatever the command
	if _, err := os.Stat(nodeDir); errors.Is(err, fs.ErrNotExist) {
		if err := install(nodeDir); err != nil {
			fail(err)
		}
	} else if err != nil {
		fail(err)
	}

	node := filepath.Join(nodeBinDir(nodeDir), "node")
	// Pi is installed globally into the bundled Node.js. npm puts global packages
	// in <prefix>/lib/node_modules, except on Windows where it's <prefix>/node_modules
	modules := filepath.Join(nodeDir, "lib", "node_modules")
	if runtime.GOOS == "windows" {
		node += ".exe"
		modules = filepath.Join(nodeDir, "node_modules")
	}
	cli := filepath.Join(modules, "@earendil-works", "pi-coding-agent", "dist", "bundle", "cli.js")

	// The node arguments to run; run only returns on failure
	var nodeArgs []string
	switch {
	case portable && args[1] == "node":
		nodeArgs = args[2:]
	case portable && args[1] == "npm":
		// npm's own entry script, the same on every OS (no npm.cmd on Windows)
		nodeArgs = append([]string{filepath.Join(modules, "npm", "bin", "npm-cli.js")}, args[2:]...)
	default:
		if _, err := os.Stat(cli); errors.Is(err, fs.ErrNotExist) {
			fail(fmt.Errorf("Pi is missing from %s, delete that folder to reinstall it on the next start", nodeDir))
		}
		nodeArgs = append([]string{cli}, args...)
	}

	if err := run(node, nodeArgs); err != nil {
		fail(fmt.Errorf("run %s: %w", node, err))
	}
}

// portableHome returns $PI_PORTABLE_HOME, or pi_home next to the executable.
func portableHome() (string, error) {
	if home := os.Getenv("PI_PORTABLE_HOME"); home != "" {
		return filepath.Abs(home)
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// Resolve symlinks so /usr/local/bin/pi -> /opt/pi/pi uses /opt/pi/pi_home
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "pi_home"), nil
}

// nodeBinDir is where node and npm live inside a Node.js install.
func nodeBinDir(nodeDir string) string {
	if runtime.GOOS == "windows" {
		return nodeDir
	}
	return filepath.Join(nodeDir, "bin")
}

func prependPath(dir string) {
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "pi:", err)
	os.Exit(1)
}
