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

// https://stackoverflow.com/questions/70394814/create-new-object-of-typed-value-via-go-go-1-18-generics
// https://gotipplay.golang.org/p/IJErmO1mrJh

package plugin

import (
	"fmt"
	"io"
	"os/exec"
)

type Plugin interface {
	//	*Base64 | *GPG | *Plaintext
	Configure() error
	Decrypt([]byte) ([]byte, error)
	Encrypt([]byte) ([]byte, error)
	GetType() string
}

//type Factory[T any] struct{}
//
//func (f Factory[T]) Create() *T {
//	var a T
//	return &a
//}

func spawnGPG(cmd string, b []byte) ([]byte, error) {
	gpgCmd := exec.Command("bash", "-c", cmd)
	gpgIn, err := gpgCmd.StdinPipe()
	if err != nil {
		return nil, err
	}

	gpgOut, err := gpgCmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	gpgCmd.Start()
	gpgIn.Write(b)
	gpgIn.Close()

	gpgBytes, err := io.ReadAll(gpgOut)
	if err != nil {
		return nil, err
	}

	err = gpgCmd.Wait()
	if err != nil {
		return nil, err
	}
	return gpgBytes, nil
}

type PluginConfigs map[string]func() Plugin

var pluginConfigs = make(PluginConfigs)

func GetPlugin(name string) (Plugin, error) {
	fn, ok := pluginConfigs[name]
	if !ok {
		return nil, fmt.Errorf("The `%s` plugin does not exist", name)
	}
	return fn(), nil
}

func GetRegisteredPlugins() PluginConfigs {
	return pluginConfigs
}

func RegisterPlugin(name string, fn func() Plugin) {
	pluginConfigs[name] = fn
}
