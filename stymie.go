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

package stymie

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/btoll/diceware"
	"github.com/btoll/sillypass"
	"github.com/btoll/stymie/plugin"
)

var configFile = "config.json"
var stymieDir = ".stymie.d"

func formatError(err error) error {
	return fmt.Errorf("[ERROR] %v\n", err)
}

func getStymieDir() string {
	var path string
	if path = os.Getenv("STYMIE"); path == "" {
		path = os.Getenv("HOME")
	}
	return fmt.Sprintf("%s/%s", path, stymieDir)
}

func GetConfigFile() string {
	return fmt.Sprintf("%s/%s", getStymieDir(), configFile)
}

func GetConfigFileContents() ([]byte, error) {
	return os.ReadFile(GetConfigFile())
}

func GetPluginName(config []byte) (string, error) {
	pluginRawConfig := struct {
		Plugin json.RawMessage `json:"plugin"`
	}{}
	err := json.Unmarshal(config, &pluginRawConfig)
	if err != nil {
		return "", err
	}
	plug := struct {
		Name string `json:"name"`
	}{}
	err = json.Unmarshal(pluginRawConfig.Plugin, &plug)
	if err != nil {
		return "", err
	}
	return plug.Name, nil
}

// This function will also decrypt the keys.
func GetStymieConfig(config []byte) (*Stymie, error) {
	name, err := GetPluginName(config)
	if err != nil {
		return nil, err
	}
	p, err := plugin.GetPlugin(name)
	if err != nil {
		return nil, err
	}
	stymieConfig := &Stymie{
		Plugin: p,
	}
	err = json.Unmarshal(config, &stymieConfig)
	if err != nil {
		return nil, err
	}
	return stymieConfig, nil
}

type PasswordConfig struct {
	Diceware  int `json:"diceware"`  // Number of words in a Diceware passphrase.
	Sillypass int `json:"sillypass"` // Number of characters in a Sillypass password.
}

type Keys map[string]*Key

type Key struct {
	Fields map[string]string `json:"fields"`
}

type StymieConfig struct {
}

type Stymie struct {
	Dir            string          `json:"dir"`
	Plugin         plugin.Plugin   `json:"plugin"`
	PasswordConfig *PasswordConfig `json:"passphraseConfig"`
	Keys           []byte          `json:"keys"`
}

func New(name string, p plugin.Plugin) *Stymie {
	return &Stymie{
		Dir:    getStymieDir(),
		Plugin: p,
		PasswordConfig: &PasswordConfig{
			Diceware:  6,
			Sillypass: 12,
		},
		Keys: []byte{},
	}
}

func (s *Stymie) addNewFields(k *Key) *Key {
	var str, n, v string

	fmt.Print("Create another field? [y/N]: ")
	fmt.Scanf("%s", &str)
	switch str {
	case "y":
		fallthrough
	case "Y":
	OuterLoop:
		for {
			scanner := bufio.NewScanner(os.Stdin)
			fmt.Print("Name: ")
			for scanner.Scan() {
				n = scanner.Text()
				if n == "" {
					fmt.Println("Cannot be blank.")
					continue OuterLoop
				}
				break
			}
			fmt.Print("Value: ")
			for scanner.Scan() {
				v = scanner.Text()
				break
			}
			if err := scanner.Err(); err != nil {
			}
			k.Fields[n] = v
			break
		}
		s.addNewFields(k)
	}
	return k
}

func (s Stymie) Configure() error {
	var str string
	var i int

	fmt.Printf("Enter the full path of the directory into which `stymie` will install %s [~]: ", stymieDir)
	fmt.Scanf("%s", &str)
	if str != "" {
		s.Dir = fmt.Sprintf("%s/%s", str, stymieDir)
	}

	// Pass off to a user-configured method to determine its own customization.
	err := s.Plugin.Configure()
	if err != nil {
		return err
	}

	fmt.Printf("How many words should Diceware use to generate a passphrase? [%d]: ", s.PasswordConfig.Diceware)
	fmt.Scanf("%s", &str)
	i, _ = strconv.Atoi(str)
	// Equals zero if there was an error, such as a user entering characters that
	// couldn't be converted to an integer.
	// So, don't check for and return an error.
	if i != 0 {
		s.PasswordConfig.Diceware = i
	}

	fmt.Printf("How many characters should Sillypass use to generate a password? [%d]: ", s.PasswordConfig.Sillypass)
	fmt.Scanf("%s", &str)
	// Equals zero if there was an error, such as a user entering characters that
	// couldn't be converted to an integer.
	// So, don't check for and return an error.
	i, _ = strconv.Atoi(str)
	if i != 0 {
		s.PasswordConfig.Sillypass = i
	}

	return nil
}

func (s *Stymie) Decrypt(b []byte) ([]byte, error) {
	return s.Plugin.Decrypt(b)
}

func (s *Stymie) Encrypt(b []byte) ([]byte, error) {
	return s.Plugin.Encrypt(b)
}

func (s *Stymie) GetDecryptedKeys() (Keys, error) {
	b, err := s.Decrypt(s.Keys)
	if err != nil {
		return nil, err
	}
	keys := Keys{}
	err = json.Unmarshal(b, &keys)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (s *Stymie) GeneratePassphrase(fn func() string) string {
	var t string
	str := fn()
	fmt.Println(str)

	fmt.Print("Accept? [Y/n]: ")
	fmt.Scanf("%s", &t)
	switch t {
	case "n":
		fallthrough
	case "N":
		return s.GeneratePassphrase(fn)
	default:
		// Remove spaces (nop for Sillypass).
		return strings.ReplaceAll(str, " ", "")
	}
}

func (s *Stymie) GetKeyFields() *Key {
	k := &Key{
		Fields: make(map[string]string),
	}

	var str string

	fmt.Print("URL: ")
	// Note that we don't care if there's an error here!
	fmt.Scanf("%s", &str)

	k.Fields["url"] = str

	for {
		fmt.Print("Username: ")
		if _, err := fmt.Scanf("%s", &str); err != nil {
			fmt.Println("Cannot be blank.")
		} else {
			k.Fields["username"] = str
			break
		}
	}

	fmt.Println("Password generation method:")
	k.Fields["password"] = s.GetPassword()
	k = s.addNewFields(k)

	return k
}

func (s *Stymie) GetPassword() string {
	var str string

	fmt.Println("\t(1) Diceware (passphrase)")
	fmt.Println("\t(2) Sillypass (mixed-case, alphanumeric, random characters)")
	fmt.Println("\t(3) I'll generate it myself")
	fmt.Println("\t(4) Skip")
	fmt.Print("Select [1]: ")
	fmt.Scanf("%s", &str)
	switch str {
	case "2":
		return s.GeneratePassphrase(func() string {
			return sillypass.Generate(s.PasswordConfig.Sillypass)
		})
	case "3":
		for {
			fmt.Print("Custom password: ")
			if _, err := fmt.Scanf("%s", &str); err != nil {
				fmt.Println("Cannot be blank.")
			} else {
				return str
			}
		}
	case "4":
		break
	default:
		return s.GeneratePassphrase(func() string {
			return diceware.Generate(s.PasswordConfig.Diceware, "")
		})
	}

	return ""
}

func (s *Stymie) GetUpdatedFields(k *Key) *Key {
	newkey := &Key{
		Fields: make(map[string]string),
	}

	for key, value := range k.Fields {
		var newvalue string

		if key == "password" {
			var str string
			fmt.Printf("Edit %s (%s):\n", key, value)
			if str = s.GetPassword(); str == "" {
				str = value
			}
			newkey.Fields[key] = str
		} else {
			fmt.Printf("Edit %s (%s): ", key, value)
			// Usually, an error here means that nothing was entered (just a newline, e.g. [Enter]).
			if _, err := fmt.Scanf("%s", &newvalue); err != nil {
				newkey.Fields[key] = value
			} else {
				newkey.Fields[key] = newvalue
			}
		}
	}

	return s.addNewFields(newkey)
}

func (s *Stymie) Init() error {
	err := s.Configure()
	if err != nil {
		return err
	}
	err = s.MakeDir()
	if err != nil {
		return err
	}
	err = s.MakeConfigFile()
	if err != nil {
		return err
	}
	return nil
}

func (s *Stymie) MakeConfigFile() error {
	f, err := os.Create(fmt.Sprintf("%s/%s", s.Dir, configFile))
	defer f.Close()
	if err != nil {
		return formatError(err)
	}

	keys, err := json.Marshal(Keys{})
	if err != nil {
		return err
	}
	encryptedKeys, err := s.Encrypt(keys)
	if err != nil {
		return err
	}

	s.Keys = encryptedKeys

	stymieConfig, err := json.Marshal(s)
	if err != nil {
		return err
	}

	_, err = f.Write([]byte(stymieConfig))
	if err != nil {
		return formatError(err)
	}
	return nil
}

func (s *Stymie) MakeDir() error {
	if _, err := os.Stat(s.Dir); err == nil {
		return fmt.Errorf("%s already exists, exiting.", s.Dir)
	}
	return os.Mkdir(s.Dir, 0700)
}

func (s *Stymie) PutFileContents() error {
	// Back to json (maybe combine this with the actual encryption?).
	b, err := json.Marshal(s)
	if err != nil {
		return formatError(err)
	}
	err = os.WriteFile(GetConfigFile(), b, 0700)
	if err != nil {
		return formatError(err)
	}
	return nil
}
