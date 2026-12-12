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
	"encoding/base64"
)

func init() {
	RegisterPlugin("Base64",
		func() Plugin {
			return &Base64{}
		},
	)
}

type Base64 struct {
	Name string `json:"name,omitempty"`
}

func (b *Base64) Configure() error {
	b.Name = "Base64"
	return nil
}

func (b *Base64) Decrypt(chars []byte) ([]byte, error) {
	return base64.StdEncoding.DecodeString(string(chars))
}

// Note base64 encoding here will result in a double base64 encoding
// when writing the []byte field to the config file.
//
// First, it base64 encodes here and returns the base64 encoded
// []byte field.  Then, when marshaling a []byte field, it will base64
// encode again (this is the default behavior for encoding/json since it
// must encode safely to store as json).
func (b *Base64) Encrypt(chars []byte) ([]byte, error) {
	dst := make([]byte, base64.StdEncoding.EncodedLen(len(chars)))
	base64.StdEncoding.Encode(dst, chars)
	return dst, nil
}

func (b *Base64) GetType() string {
	return b.Name
}
