package stymie

import (
	"fmt"
	"os"
	"testing"
)

func TestGetConfigFile(t *testing.T) {
	tests := map[string]struct {
		in   func() string
		want func() string
	}{
		"config file location defaults to HOME dir": {
			in: func() string {
				// Because the tests are in a map, they could be called in any order.
				// If STYMIE is set, this test will fail, so prevent it by being proactive.
				err := os.Setenv("STYMIE", "")
				if err != nil {
					return "could not unset STYMIE env var"
				}
				return GetConfigFile()
			},
			want: func() string {
				return fmt.Sprintf("%s/.stymie.d/config.json", os.Getenv("HOME"))
			},
		},
		"custom config file location set to value of STYMIE env var": {
			in: func() string {
				err := os.Setenv("STYMIE", "/tmp")
				if err != nil {
					return "could not get STYMIE env var"
				}
				return GetConfigFile()
			},
			want: func() string {
				return fmt.Sprintf("%s/.stymie.d/config.json", os.Getenv("STYMIE"))
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got, want := test.in(), test.want(); got != want {
				t.Errorf("got %s; want %s", got, want)
			}
		})
	}
}

func TestGetPluginName(t *testing.T) {
	var config = `
{
  "dir": "/home/btoll/.stymie.d",
  "plugin": {
    "name": "Plaintext"
  },
  "passphraseConfig": {
    "diceware": 6,
    "sillypass": 12
  },
  "keys": "e30="
}
`
	name, err := GetPluginName([]byte(config))
	if err != nil {
		t.Error(err)
	}
	if name != "Plaintext" {
		t.Errorf("got %s; want Plaintext", name)
	}
}

func TestGetStymieConfig(t *testing.T) {
	var tests = []struct {
		config []byte
		plugin string
		key    string
	}{
		{
			config: []byte(`
{
  "dir": "/home/btoll/.stymie.d",
  "plugin": {
    "name": "Plaintext"
  },
  "passphraseConfig": {
    "diceware": 6,
    "sillypass": 12
  },
  "keys": "eyJqaW1teSI6eyJmaWVsZHMiOnsicGFzc3dvcmQiOiJoZXJyaW5nIiwidXJsIjoiamltbXktaGVycmluZy5jb20iLCJ1c2VybmFtZSI6ImppbW15In19fQ=="
}
`),
			plugin: "Plaintext",
			key:    "jimmy",
		},
		{
			config: []byte(`
{
  "dir": "/home/btoll/.stymie.d",
  "plugin": {
	"name": "Base64"
  },
  "passphraseConfig": {
	"diceware": 6,
	"sillypass": 12
  },
  "keys": "ZXlKcmFXeG5iM0psSWpwN0ltWnBaV3hrY3lJNmV5SnFiMklpT2lKelkybGxibU5sSUdacFkzUnBiMjRnZDNKcGRHVnlJaXdpY0dGemMzZHZjbVFpT2lKMGNtOTFkQ0lzSW5WeWJDSTZJbXRwYkdkdmNtVXRkSEp2ZFhRdVkyOXRJaXdpZFhObGNtNWhiV1VpT2lKcmFXeG5iM0psSW4xOWZRPT0="
}
`),
			plugin: "Base64",
			key:    "kilgore",
		},
	}

	for _, tt := range tests {
		t.Run(tt.plugin, func(t *testing.T) {
			s, err := GetStymieConfig(tt.config)
			if err != nil {
				// TODO
			}
			if got, want := s.Plugin.GetType(), tt.plugin; got != want {
				t.Errorf("got %s; want %s", got, want)
			}
			keys, err := s.GetDecryptedKeys()
			if err != nil {
				// TODO
			}
			kk, _ := s.Decrypt(s.Keys)
			fmt.Printf("%s\n", kk)
			if _, ok := keys[tt.key]; !ok {
				t.Errorf("got %s, but the key does not exist", tt.key)
			}
		})
	}
}
