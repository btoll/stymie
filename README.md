# stymie

"Let's stymie the bad guys together, friend."

## Usage

```bash
$ stymie -h
`stymie` is a password manager that uses GPG to encrypt and sign all the things.

Usage:
  stymie [command]

Available Commands:
  add         Add a new key
  completion  Generate the autocompletion script for the specified shell
  edit        Edit a key
  generate    Generates a Diceware passphrase
  get         Get the fields of the given key
  has         Returns `true` if the key exists, `false` otherwise
  help        Help about any command
  init        Initializes the `stymie` database
  list        List all saved keys
  rm          Delete a key

Flags:
  -h, --help   help for stymie

Use "stymie [command] --help" for more information about a command.
```

### Additional Options for `stymie get`

```bash
$ stymie help get
Get the fields of the given key

Usage:
  stymie get [flags]

Flags:
  -f, --field string   Print only the specified field
  -h, --help           help for get
      --shadow         Obfuscate the password
```

## Details

- No need to remember another password, `stymie` will use the default GPG key.
- Create any number of key fields beyond the default username and password.  For example:

```
username: 'derp',
password: '1234',
SSN: '123-45-6789',
securityAnswer: '1st Avenue'
```

- Since everything is stored in `.stymie.d/`, it's easy to port between systems.
    + Set the `STYMIE` environment variable to the location of the config (defaults to `HOME`).
- GPG end-to-end encryption allows `stymie` to be safely versioned.
    + Or, install your own plugin to perform encryption.
- Generate passwords using [Diceware], [Sillypass] or enter a custom password.

## Security Features

- Uses GPG/PGP public-key cryptography to encrypt everything (even configs).
- Uses OS-level permissions-based access control so only the user can view and list any files created by the user.
- Encrypts using the `--hidden-recipient` flag so as to not include the recipient's key ID in the encrypted file.
- Optionally, asks to set `$HISTIGNORE` so `stymie` commands aren't stored in history.
    + As an alternative to setting `$HISTIGNORE`, most shells by default allow for any command preceded by a `[[SPACE]]` to be ignored by history.
    + Check the value of `$HISTCONTROL` for support.

## Plugins

While GPG is the default plugin for encrypting the passphrases, it is possible to create and install your own plugins.

This is easy to do.  Simply, add a new type to the [`plugin`] directory that satisfies the `Plugin` interface:

```go
type Plugin interface {
    Configure() error
    Decrypt([]byte) ([]byte, error)
    Encrypt([]byte) ([]byte, error)
    GetType() string
}
```

And, register the new plugin type in the `init` function:

```go
func init() {
    RegisterPlugin("GPG",
        func() Plugin {
            return &GPG{}
        },
    )
}
```

Build the program, and your plugin will be included when creating the `.stymie.d` and its config when running the `init` command:

```bash
stymie init
```

> Check out the [`plugin`] directory for examples of the default installed plugins.

## Installation

go get github.com/btoll/stymie

## Suggestions

- Use `gpg-agent` to save typing.
- Create a [ram disk], which doesn't use swap space and leaves no trace on the host system.

## Examples

Install `stymie`:

```bash
stymie init
```

- Installs to user's home directory by default.
- To install in multiple locations, specify different directories when installing and use the `STYMIE` environment variable to switch between installations:

```bash
STYMIE=/tmp/foo stymie get chompsky
```

Create the `kilgore` key:

```bash
stymie add kilgore
URL: kilgore-trout.com
Username: kilgore
Password generation method:
        (1) Diceware (passphrase)
        (2) Sillypass (mixed-case, alphanumeric, random characters)
        (3) I'll generate it myself
        (4) Skip
Select [1]: 3
Custom password: trout
Create another field? [y/N]: y
Name: job
Value: science fiction writer
Create another field? [y/N]:
[stymie] Successfully created key.
```

Edit the `example.com` key:

```bash
stymie edit example.com
```

Get just the `username` field value from the `example.com` key:

```bash
stymie get example.com --field username
```

Get just the `password` field value from the `example.com` key and copy it to the system clipboard:

```bash
stymie get example.com --field password | xsel -b
```

## Debugging

Decrypt the keys:

```bash
< ~/.stymie.d/config.json jq --raw-output .keys | base64 --decode | gpg -d
```

## License

[GPLv3](COPYING)

## Author

Benjamin Toll

[Diceware]: https://github.com/btoll/diceware
[Sillypass]: https://github.com/btoll/sillypass
[ram disk]: https://wiki.debian.org/ramfs
[js]: https://github.com/btoll/stymie
[`plugin`]: https://github.com/btoll/stymie/tree/master/plugin

