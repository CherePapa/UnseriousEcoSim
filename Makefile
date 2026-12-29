BINARY_NAME=ecosim.exe
WEB_BINARY=ecosim-web.exe

.PHONY: all run run-fyne build web test vet tidy clean

all: build

# Запуск десктопной игры (Wails GUI, нужны теги desktop,production)
run:
	cd desktop-ui && npm run build
	go run -tags "desktop,production" ./cmd/desktop

# Запасной запуск старого интерфейса (Fyne)
run-fyne:
	go run ./cmd/desktop-fyne

build:
	cd desktop-ui && npm run build
	go build -tags "desktop,production" -ldflags="-H=windowsgui -s -w" -o $(BINARY_NAME) ./cmd/desktop

# Запуск веб-версии (http://localhost:8080)
web:
	go run ./cmd/web

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -f $(BINARY_NAME) $(WEB_BINARY)
