# Variabel agar mudah diubah jika path berubah
MAIN_PATH = ./cmd/server/main.go
APP_NAME = job_portal

# Menjalankan aplikasi langsung dengan go run
.PHONY: run
run:
	go run $(MAIN_PATH)

# Build menjadi file binary
.PHONY: build
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

# Build lalu jalankan binary-nya
.PHONY: start
start: build
	./bin/$(APP_NAME)
