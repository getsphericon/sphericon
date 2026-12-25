// Command sphericon is the binary of the Enterprise Edition, which without a License key is the core.
package main

import (
	eecommands "github.com/getsphericon/sphericon/ee/commandline/commands"
	"github.com/getsphericon/sphericon/internal/commandline/commands"
)

func main() { commands.Main(eecommands.Edition) }
