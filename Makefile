BINARY_NAME=dist/Unserious EcoSim.exe
WEB_BINARY=dist/ecosim-web.exe

.PHONY: all run run-fyne build release installer web test vet tidy clean

all: build

# Собрать интерфейс и запустить десктоп (Wails GUI, теги desktop,production)
run:
	cd desktop-ui && npm run build
	go run -tags "desktop,production" ./cmd/desktop

# Запасной интерфейс на Fyne (без Wails)
run-fyne:
	go run ./cmd/desktop-fyne

# Собрать exe в dist/ (интерфейс + Go)
build:
	cd desktop-ui && npm run build
	go build -tags "desktop,production" -ldflags="-H=windowsgui -s -w" -o "$(BINARY_NAME)" ./cmd/desktop

# Полный релиз: exe + установщик Inno Setup + zip для itch.io в dist/
release:
	powershell -ExecutionPolicy Bypass -File scripts/release.ps1

# Только установщик (нужен готовый dist/Unserious EcoSim.exe)
installer:
	iscc packaging/installer/UnseriousEcoSim.iss

# Запустить старую веб-версию (http://localhost:8080)
web:
	go run ./cmd/web

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf dist
