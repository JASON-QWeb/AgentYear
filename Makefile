STAGE := build/image
APP := $(STAGE)/Agent年度回顾.app
RES := $(APP)/Contents/Resources
BIN := $(APP)/Contents/MacOS/AgentYear
VERSION := $(shell node -p "require('./package.json').version")
DMG := release/AgentYear-$(VERSION)-universal.dmg
export MACOSX_DEPLOYMENT_TARGET = 14.0
export CGO_ENABLED = 1
export CGO_CFLAGS = -O2 -fobjc-arc -mmacosx-version-min=14.0
SIGN_ID ?= -
.PHONY: all app assets test dmg windows notarized
all: dmg

windows:
	npm run build:windows

build/arm64 build/amd64: build/%: $(filter-out %_test.go,$(wildcard *.go)) mac_darwin.m go.mod go.sum
	mkdir -p build
	GOARCH=$* go build -trimpath -buildvcs=false -tags sqlite_omit_load_extension -ldflags='-s -w' -o $@ .

build/icons.json: scripts/assets.mjs assets/companions.svg web/styles.css package-lock.json
	node scripts/assets.mjs

test: build/icons.json
	go test -tags sqlite_omit_load_extension -timeout 3m ./...
	node_modules/.bin/tsc --noEmit
	node --test tests/*.test.mjs

assets: build/icons.json
	mkdir -p $(RES) $(APP)/Contents/MacOS
	cp Info.plist $(APP)/Contents/
	cp web/index.html web/styles.css $(RES)/
	cp node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2 $(RES)/inter.woff2
	node_modules/.bin/esbuild web/main.tsx --bundle --minify --jsx=automatic --target=safari17 --define:process.env.NODE_ENV='"production"' --outfile=$(RES)/annual.js
	cat LICENSE web/LobeIcons.LICENSE node_modules/{react,react-dom,lucide-react,@fontsource-variable/inter}/LICENSE node_modules/scheduler/LICENSE node_modules/{gt-react,gt-i18n,generaltranslation,valibot}/LICENSE.md node_modules/@generaltranslation/*/LICENSE.md > $(RES)/LICENSES.txt
	go list -m -f '{{if .Dir}}{{.Dir}}{{end}}' all | while read -r d; do if [ -f "$$d/LICENSE" ]; then cat "$$d/LICENSE"; fi; done >> $(RES)/LICENSES.txt
	swift web/Icon.swift build/Annual.iconset
	iconutil -c icns build/Annual.iconset -o $(RES)/Annual.icns

app: build/arm64 build/amd64 assets
	lipo -create build/arm64 build/amd64 -output $(BIN)
	codesign --force --options runtime --sign "$(SIGN_ID)" $(APP)
	codesign --verify --strict --deep $(APP)
	! otool -L $(BIN) |grep -E '/opt/|/usr/local/'

dmg: app
	mkdir -p release
	ln -sfn /Applications $(STAGE)/Applications
	cp $(RES)/Annual.icns $(STAGE)/.VolumeIcon.icns
	bash scripts/disk-image.sh $(STAGE) $(DMG)
	swift scripts/DiskIcon.swift $(RES)/Annual.icns $(DMG)
	codesign --force --sign "$(SIGN_ID)" $(DMG)
	hdiutil verify -quiet $(DMG)

# Keep local ad-hoc builds separate from the versioned, public release.
notarized:
	@test -n "$(SIGN_ID)" && test "$(SIGN_ID)" != "-" || { echo 'Set SIGN_ID to a Developer ID Application identity'; exit 1; }
	@test -n "$(NOTARY_PROFILE)" || { echo 'Set NOTARY_PROFILE to a notarytool keychain profile'; exit 1; }
	bash scripts/notarize.sh "$(VERSION)" "$(SIGN_ID)" "$(NOTARY_PROFILE)"
