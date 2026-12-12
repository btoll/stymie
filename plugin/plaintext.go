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

func init() {
	RegisterPlugin("Plaintext",
		func() Plugin {
			return &Plaintext{}
		},
	)
}

type Plaintext struct {
	Name string `json:"name,omitempty"`
}

func (p *Plaintext) Configure() error {
	p.Name = "Plaintext"
	return nil
}

func (p *Plaintext) Decrypt(b []byte) ([]byte, error) {
	return b, nil
}

func (p *Plaintext) Encrypt(b []byte) ([]byte, error) {
	return b, nil
}

func (p *Plaintext) GetType() string {
	return p.Name
}
