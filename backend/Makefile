.PHONY: run test test-int lint check-tidy db-create migrate-up migrate-down seed db-reset

# Muat backend/.env (jika ada) sebagai env untuk semua target.
-include .env
export

run:
	go run ./cmd/api

test:
	go test ./...

test-int:
	go test -tags=integration ./...

lint:
	go vet ./...

check-tidy:
	@! find . -name '*.go' | grep -E '/(tests|testing|scratch|tmp)/|/(test[0-9]*|debug|coba|temp)\.go$$|_test_v[0-9]' || (echo "File test/scratch tidak rapi!" && exit 1)

# ---- database lokal (butuh psql + golang-migrate CLI, DATABASE_URL dari .env) ----
db-create:
	@psql "$$(echo $(DATABASE_URL) | sed -E 's#/[^/?]+(\?|$$)#/postgres\1#')" -tc "SELECT 1 FROM pg_database WHERE datname = 'drafdulu'" | grep -q 1 \
		|| psql "$$(echo $(DATABASE_URL) | sed -E 's#/[^/?]+(\?|$$)#/postgres\1#')" -c "CREATE DATABASE drafdulu"

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

# Data dummy untuk pengembangan. JANGAN dijalankan ke database produksi.
seed:
	psql "$(DATABASE_URL)" -v ON_ERROR_STOP=1 -q -f seeds/dev.sql

# Berurutan (bukan prasyarat) supaya aman walau make dijalankan dengan -j.
db-reset:
	$(MAKE) db-create
	$(MAKE) migrate-up
	$(MAKE) seed
