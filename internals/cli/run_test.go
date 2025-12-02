// Copyright (c) 2024- Canonical Ltd.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License version 3 as
// published by the Free Software Foundation.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.
package cli

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/canonical/pebble/client"
	"github.com/canonical/pebble/cmd"
	"gopkg.in/check.v1"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

type runSuite struct{}

var _ = check.Suite(&runSuite{})

func (s *runSuite) TestRun(c *check.C) {
	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	oldStdout := Stdout
	oldStderr := Stderr
	Stdout = &stdout
	Stderr = &stderr
	defer func() {
		Stdout = oldStdout
		Stderr = oldStderr
	}()

	// Mock os.Exit to avoid exiting the test
	oldOsExit := osExit
	var exitCode int
	osExit = func(code int) {
		exitCode = code
	}
	defer func() {
		osExit = oldOsExit
	}()

	// Test with a simple command that doesn't require a client
	os.Args = []string{"pebble", "version"}
	err := Run(nil)
	c.Assert(err, check.IsNil)
	c.Assert(stdout.String(), check.Matches, `(?s).*client.*`)
	c.Assert(stderr.String(), check.Equals, "")
	c.Assert(exitCode, check.Equals, 0)
}

func (s *runSuite) TestRunCommandRequired(c *check.C) {
	var stdout, stderr bytes.Buffer
	oldStdout := Stdout
	oldStderr := Stderr
	Stdout = &stdout
	Stderr = &stderr
	defer func() {
		Stdout = oldStdout
		Stderr = oldStderr
	}()

	os.Args = []string{"pebble"}
	err := Run(nil)
	c.Assert(err, check.IsNil)
	c.Assert(stdout.String(), check.Matches, `(?s).*Usage: pebble <command>.*`)
}

func (s *runSuite) TestRunUnknownCommand(c *check.C) {
	var stderr bytes.Buffer
	oldStderr := Stderr
	Stderr = &stderr
	defer func() {
		Stderr = oldStderr
	}()

	os.Args = []string{"pebble", "unknown-command"}
	err := Run(nil)
	c.Assert(err, check.NotNil)
	c.Assert(err.Error(), check.Equals, `unknown command "unknown-command", see 'pebble help'`)
}

func (s *runSuite) TestGetEnvPaths(c *check.C) {
	// Unset env vars to test defaults
	os.Unsetenv("PEBBLE")
	os.Unsetenv("PEBBLE_SOCKET")

	pebbleDir, socketPath := getEnvPaths()
	c.Assert(pebbleDir, check.Equals, cmd.DefaultDir)
	c.Assert(socketPath, check.Equals, cmd.DefaultDir+"/.pebble.socket")

	// Set custom env vars
	os.Setenv("PEBBLE", "/tmp/pebble")
	os.Setenv("PEBBLE_SOCKET", "/tmp/pebble.sock")

	pebbleDir, socketPath = getEnvPaths()
	c.Assert(pebbleDir, check.Equals, "/tmp/pebble")
	c.Assert(socketPath, check.Equals, "/tmp/pebble.sock")
}

func (s *runSuite) TestLoadAndSaveCLIState(c *check.C) {
	// Create a temporary directory for config
	tmpDir := c.MkDir()
	os.Setenv("XDG_CONFIG_HOME", tmpDir)
	defer os.Unsetenv("XDG_CONFIG_HOME")

	socketPath := "/tmp/pebble.sock"
	state, err := loadCLIState(socketPath)
	c.Assert(err, check.IsNil)
	c.Assert(state, check.NotNil)

	// Modify the state and save it
	state.NoticesLastListed = time.Now()
	err = saveCLIState(socketPath, state)
	c.Assert(err, check.IsNil)

	// Load the state again and check if it's the same
	newState, err := loadCLIState(socketPath)
	c.Assert(err, check.IsNil)
	c.Assert(newState.NoticesLastListed.Unix(), check.Equals, state.NoticesLastListed.Unix())
}

func (s *runSuite) TestErrorToMessage(c *check.C) {
	// Test with a client.Error
	clientErr := &client.Error{
		Kind:    client.ErrorKindLoginRequired,
		Message: "login required",
	}
	msg, err := errorToMessage(clientErr)
	c.Assert(err, check.NotNil)
	c.Assert(err.Error(), check.Matches, "login required .*")
	c.Assert(msg, check.Equals, "")

	// Test with a different error
	someErr := fmt.Errorf("some error")
	msg, err = errorToMessage(someErr)
	c.Assert(err, check.Equals, someErr)
	c.Assert(msg, check.Equals, "")
}

func (s *runSuite) TestApplyPersonality(c *check.C) {
	result := applyPersonality("Hello, {{.DisplayName}}!")
	c.Assert(result, check.Equals, "Hello, Pebble!")
}
