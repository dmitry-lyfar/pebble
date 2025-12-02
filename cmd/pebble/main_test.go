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
package main

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"gopkg.in/check.v1"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

// TestMain is a special function that is executed before any tests are run.
// It allows us to control the test execution. Here, we use it to re-run the
// test binary in a special mode to test the main() function itself.
func TestMain(m *testing.M) {
	// If we are in the subprocess, run the actual main function.
	switch os.Getenv("GO_TEST_MODE_PROCESS") {
	case "TestRunMainSuccess":
		os.Args = []string{"pebble", "version"}
		main()
		return
	case "TestRunMainError":
		os.Args = []string{"pebble", "unknown-command"}
		main()
		return
	}

	// If not in a subprocess, run the tests as normal.
	os.Exit(m.Run())
}

type mainSuite struct{}

var _ = check.Suite(&mainSuite{})

func (s *mainSuite) TestRunMainSuccess(c *check.C) {
	// Re-run the test binary, which will be caught by TestMain
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "GO_TEST_MODE_PROCESS=TestRunMainSuccess")

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	c.Assert(err, check.IsNil, check.Commentf("Output: %s", out.String()))
	// The version command prints "client" and "server" versions.
	c.Assert(out.String(), check.Matches, `(?s).*client.*`)
}

func (s *mainSuite) TestRunMainError(c *check.C) {
	// Re-run the test binary, which will be caught by TestMain
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "GO_TEST_MODE_PROCESS=TestRunMainError")

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	c.Assert(err, check.NotNil, check.Commentf("Stderr: %s", stderr.String()))
	exitErr, ok := err.(*exec.ExitError)
	c.Assert(ok, check.Equals, true)
	c.Assert(exitErr.ExitCode(), check.Equals, 1)
	c.Assert(stderr.String(), check.Matches, `(?s).*error: unknown command.*`)
}
