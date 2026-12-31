GO ?= go
PREFIX ?= $(HOME)/.local
DESTDIR ?=
ARGS ?=

.PHONY: build run test vet check fmt install clean help

build: ## Compilar ./docv sin iniciar el servidor
	$(GO) build -trimpath -o ./docv ./cmd/docv

run: build ## Ejecutar docv (ejemplo: make run ARGS="-no-browser btop")
	./docv $(ARGS)

test: ## Ejecutar las pruebas con detección de carreras
	$(GO) test -race ./...

vet: ## Ejecutar el análisis estático de Go
	$(GO) vet ./...

check: vet test build ## Analizar, probar y compilar

fmt: ## Formatear el código Go
	$(GO) fmt ./...

install: build ## Instalar en $(PREFIX)/bin (por defecto ~/.local/bin)
	install -Dm755 ./docv "$(DESTDIR)$(PREFIX)/bin/docv"

clean: ## Eliminar el binario local
	rm -f ./docv

help: ## Mostrar los comandos disponibles
	@awk -F ':.*## ' '/^[a-z]+:.*## / {printf "  make %-9s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
