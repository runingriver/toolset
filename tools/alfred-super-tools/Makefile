PROJECT  := alfred-super-tools
WORKFLOW := dist/Alfred-Super-Tools.alfredworkflow
PACKAGE  := build/package

.PHONY: all build dist install verify clean

all: dist

build:
	rm -rf build
	mkdir -p $(PACKAGE)/bin $(PACKAGE)/icons
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $(PACKAGE)/bin/$(PROJECT)-arm64 ./cmd/$(PROJECT)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(PACKAGE)/bin/$(PROJECT)-amd64 ./cmd/$(PROJECT)
	go run ./cmd/workflowgen -output $(PACKAGE)/info.plist
	cp _workflow/run.sh $(PACKAGE)/run.sh
	base64 -D -i _workflow/assets/workflow.png.base64 -o $(PACKAGE)/icon.png
	base64 -D -i _workflow/assets/otp.png.base64 -o $(PACKAGE)/icons/otp.png
	base64 -D -i _workflow/assets/ts.png.base64 -o $(PACKAGE)/icons/ts.png
	cp -R LICENSE licenses $(PACKAGE)/
	chmod +x $(PACKAGE)/run.sh $(PACKAGE)/bin/$(PROJECT)-arm64 $(PACKAGE)/bin/$(PROJECT)-amd64

verify: build
	plutil -lint $(PACKAGE)/info.plist
	file $(PACKAGE)/bin/$(PROJECT)-arm64 | grep -q "arm64"
	file $(PACKAGE)/bin/$(PROJECT)-amd64 | grep -q "x86_64"
	test -x $(PACKAGE)/run.sh
	test -s $(PACKAGE)/icon.png
	test -s $(PACKAGE)/icons/otp.png
	test -s $(PACKAGE)/icons/ts.png

dist: verify
	rm -rf dist
	mkdir -p dist
	cd $(PACKAGE) && zip -qr ../../$(WORKFLOW) .

install: dist
	open $(WORKFLOW)

clean:
	rm -rf build dist
