# Disc83. `make` lists what you can do.
#
#   make run                        play Disc '83 without installing it
#   make install                    put Disc83.app in /Applications (macOS)
#   make install APPDIR=~/Applications
#
# APPDIR:  where `install` puts the app, and where `uninstall` looks for it.
# TRASH:   where `uninstall` moves the app. Nothing is deleted outright.
# VERSION: shown in Finder and by `disc83 --version`.
APPDIR  ?= /Applications
TRASH   ?= $(HOME)/.Trash
VERSION ?= 1.0.12

GOFILES = $(shell find . -name '*.go' -not -path './.*') go.mod go.sum $(wildcard internal/ui/*.kage)

.PHONY: help run build app dist install uninstall test e2e check screenshot art payback clean

help:
	@echo "make run          play Disc '83 without installing it"
	@echo "make install      put Disc83.app in $(APPDIR)  (macOS)"
	@echo "make uninstall    move it to the Trash; your purse is kept"
	@echo "make test         run the tests"
	@echo
	@echo "For development: build, app, dist, e2e, check, screenshot, art, payback, clean"

run: build/disc83
	./build/disc83

build: build/disc83

build/disc83: $(GOFILES)
	@command -v go >/dev/null || { echo "Disc83 needs Go to build. Get it from https://go.dev/dl or run: brew install go"; exit 1; }
	@mkdir -p build
	go build -trimpath -ldflags "-s -w -X main.Version=$(VERSION)" -o $@ .

# Build Disc83.app: the program, its icon in every size, and a local signature.
app: build/disc83
	@[ "$$(uname)" = Darwin ] || { echo "Disc83.app is for macOS. On Linux, use: make run"; exit 1; }
	@packaging/app.sh build/disc83 $(VERSION) build/Disc83.app
	@echo "Built build/Disc83.app"

# Make the downloads for a release in dist/VERSION: a Mac app for Apple Silicon
# and Intel, and Linux programs for x86-64 and ARM. Runs on macOS.
dist:
	packaging/dist.sh $(VERSION)

# Safe to run again: it updates the installed app and leaves settings alone.
install: app
	@mkdir -p "$(APPDIR)"
	@ditto build/Disc83.app "$(APPDIR)/Disc83.app"
	@echo "Installed. Open Disc83 from $(APPDIR) or with Spotlight."

uninstall:
	@[ -d "$(APPDIR)/Disc83.app" ] || { echo "Disc83 isn't in $(APPDIR)."; exit 1; }
	@mv "$(APPDIR)/Disc83.app" "$(TRASH)/Disc83 $$(date +%Y-%m-%d-%H%M%S).app"
	@echo "Moved Disc83 to the Trash."
	@echo "Your settings and purse are still in ~/Library/Application Support/Disc83. Delete that folder to forget them."

# No window, no speakers and no real settings file: the tests use temporary ones.
test:
	go test ./...

# Start the finished game without a window, play it with the real mouse and
# keys, look at it and listen to it. The display must be awake.
e2e:
	go run ./tools/e2e

# What to run before a commit.
check:
	@test -z "$$(gofmt -l .)" || { echo "These files need gofmt:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -race ./...

# Run the real app without a window and save the README's pictures. The
# display must be awake.
screenshot:
	go run ./tools/shot -w 1600 -h 1100 -out assets risk suns series honey rules-ladder first

# Paint the icon, the banner and the social preview.
art:
	go run ./tools/shot -out assets art:icon art:banner art:social-preview

# Play 60,000 games in each of six ways and print what the machine gives back.
payback:
	go test ./internal/machine -run Payback -count=1 -v

clean:
	rm -rf build
