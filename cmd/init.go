// Copyright © 2024 Benjamin Toll <ben@benjamintoll.com>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.

/*
TODO
- 'export HISTIGNORE="stymie *:$HISTIGNORE"\n'
- if not accepting default stymie location, get full pathname to put in Dir field
- remove .stymie.d dir on error (when initializing)
*/

package cmd

import (
	"fmt"
	"os"

	"github.com/btoll/stymie"
	"github.com/btoll/stymie/plugin"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initializes the `stymie` database",
	Run: func(cmd *cobra.Command, args []string) {
		configFile := stymie.GetConfigFile()
		if _, err := os.Stat(configFile); err == nil {
			exit(fmt.Sprintf("Config file already exists (%s), aborting...", configFile))
		}
		fmt.Println("Please choose a plugin:")
		plugins := plugin.GetRegisteredPlugins()
		for key := range plugins {
			fmt.Printf("%s, ", key)
		}
		var choice string
		fmt.Printf("\n\nSelect [GPG]: ")
		fmt.Scanf("%s", &choice)
		switch choice {
		case "":
			choice = "GPG"
		}
		fn, ok := plugins[choice]
		if !ok {
			exit(fmt.Sprintf("Plugin %s not found", choice))
		}
		fmt.Printf("Installing the %s plugin.\n", choice)
		err := stymie.New(choice, fn()).Init()
		if err != nil {
			exit(fmt.Sprintf("%s", err))
		}
		fmt.Println("Installation complete!")
	},
}

func init() {
	RootCmd.AddCommand(initCmd)
}
