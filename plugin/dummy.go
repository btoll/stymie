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
	RegisterPlugin("Dummy",
		func() Plugin {
			return &Dummy{}
		},
	)
}

type Dummy struct {
	Name string `json:"name,omitempty"`
}

func (d *Dummy) Configure() error {
	d.Name = "Dummy"
	return nil
}

func (d *Dummy) Decrypt(b []byte) ([]byte, error) {
	return b, nil
}

func (d *Dummy) Encrypt(b []byte) ([]byte, error) {
	return b, nil
}

func (d *Dummy) GetType() string {
	return d.Name
}
