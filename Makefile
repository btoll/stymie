CC      	= $(shell command -v go)
#CPPFLAGS # preprocessor flags
#LDFLAGS
PACKAGE		= stymie
prefix		= $(HOME)/go
exec_prefix = ${prefix}
bindir		= $(exec_prefix)/bin

.PHONY: build audit check clean dist distcheck distclean install install-strip installcheck lint test uninstall

build:
	$(CC) build -o $(PACKAGE) ./cmd/$(PACKAGE)

audit:
	$(CC) mod tidy -diff
	$(CC) mod verify
	test -z "$(shell gofmt -l .)"
	$(CC) vet ./...
	$(CC) run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	$(CC) run golang.org/x/vuln/cmd/govulncheck@latest ./...

check:
	echo "run the test suite, if any"

# Erase anything created by `make all`.
clean:
	rm -f $(PACKAGE)

dist:
	echo "recreate package-version.tar.gz from all the source files"

#distcheck:
	# https://www.gnu.org/software/automake/manual/html_node/Preparing-Distributions.html
	# https://www.gnu.org/software/automake/manual/html_node/Checking-the-Distribution.html

# Erase anything created by `./configure`.
distclean: clean

# should this be distclean?
goclean:
	$(CC) clean -cache -modcache

# https://www.gnu.org/software/make/manual/html_node/DESTDIR.html
#
# This target can be thought of as a shorthand for
# `make install-exec install-data`.
# The former are architecture-dependent files and the latter are
# architecture-independent files.
# https://www.gnu.org/software/automake/manual/html_node/Two_002dPart-Install.html
install:
	$(CC) install ./cmd/$(PACKAGE)

install-strip:
	echo "same as \`make install\` then strip debugging symbols"

installcheck:
	echo "check the installed programs or libraries, if supported"

lint:
	golangci-lint run ./...

test:
	$(CC) test -race ./...
	$(CC) test -cover ./...
#	$(CC) test -fuzz=FuzzParse ./...

uninstall:
	-rm -f $(DESTDIR)$(bindir)/$(PACKAGE)

# ---
#
# Common settings can go in a `config.site` file.
# I.e., prefix/share/config.site will define variables in `config.site` for
# ./configure --prefix ~/usr
# https://www.gnu.org/software/automake/manual/html_node/config_002esite.html
#
# VPATH builds are a way to build packages from a read-only medium or directory.
# https://www.gnu.org/software/automake/manual/html_node/VPATH-Builds.html
#
