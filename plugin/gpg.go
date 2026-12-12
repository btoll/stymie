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

package plugin

import (
	"errors"
	"fmt"
	"strings"
)

func init() {
	RegisterPlugin("GPG",
		func() Plugin {
			return &GPG{}
		},
	)
}

// https://talks.golang.org/2012/10things.slide#4
type GPG struct {
	Name      string `json:"name,omitempty"`
	Armor     bool   `json:"armor,omitempty"`
	Sign      bool   `json:"sign,omitempty"`
	Recipient string `json:"recipient,omitempty"`
}

func (g *GPG) Configure() error {
	g.Name = "GPG"

	var s string
	fmt.Print("Enter the email address or key ID of your public key: ")
	if _, err := fmt.Scanf("%s", &s); err != nil {
		return errors.New("Public key ID cannot be blank.")
	} else {
		g.Recipient = s
	}

	fmt.Print("Should GPG/PGP encrypt the password files as binary? [Y/n]: ")
	fmt.Scanf("%s", &s)
	switch s {
	case "n":
		fallthrough
	case "N":
		g.Armor = true
	default:
		g.Armor = false
	}

	fmt.Print("Should GPG/PGP also sign the password files? (Recommended) [Y/n]: ")
	fmt.Scanf("%s", &s)
	switch s {
	case "n":
		fallthrough
	case "N":
		g.Sign = false
	default:
		g.Sign = true
	}
	return nil
}

func (g *GPG) Decrypt(b []byte) ([]byte, error) {
	return spawnGPG("gpg -d", b)
}

func (g *GPG) Encrypt(b []byte) ([]byte, error) {
	args := []string{"-r", g.Recipient}
	if g.Armor {
		args = append(args, "-a")
	}
	if g.Sign {
		args = append(args, "-s")
	}
	cmd := fmt.Sprintf("gpg %s -e", strings.Join(args, " "))
	return spawnGPG(cmd, b)
}

func (g *GPG) GetType() string {
	return g.Name
}
