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

package cmd

import (
	"fmt"

	"github.com/btoll/stymie"
	"github.com/spf13/cobra"
)

var (
	field  string
	shadow bool
)

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get the fields of the given key",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			exit("No key name provided, aborting.")
		}

		config, err := stymie.GetConfigFileContents()
		if err != nil {
			exit(fmt.Sprintf("%s", err))
		}
		stymieConfig, err := stymie.GetStymieConfig(config)
		if err != nil {
			exit(fmt.Sprintf("%s", err))
		}
		decryptedKeys, err := stymieConfig.GetDecryptedKeys()
		if err != nil {
			exit(fmt.Sprintf("%s", err))
		}

		keyname := args[0]
		if _, ok := decryptedKeys[keyname]; ok {
			if field != "" {
				if v, ok := decryptedKeys[keyname].Fields[field]; ok {
					fmt.Printf("%s\n", v)
					return
				} else {
					exit("Field doesn't exist, exiting.")
				}
			}
			fmt.Printf("[stymie] Printing key `%s`\n\n", keyname)
			for key, value := range decryptedKeys[keyname].Fields {
				if key == "password" && shadow {
					fmt.Printf("%s: ************\n", key)
					continue
				}
				fmt.Printf("%s: %s\n", key, value)
			}
		} else {
			exit("Key doesn't exist, exiting.")
		}
	},
}

func init() {
	getCmd.Flags().StringVarP(&field, "field", "f", "", "Print only the specified field")
	getCmd.Flags().BoolVar(&shadow, "shadow", false, "Obfuscate the password")
	RootCmd.AddCommand(getCmd)
}
