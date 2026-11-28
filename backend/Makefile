.PHONY: run test test-int lint check-tidy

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
