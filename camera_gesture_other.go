//go:build !windows

package main

import "os/exec"

func configureTrackerCmd(cmd *exec.Cmd) {}
