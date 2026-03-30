.PHONY: backend-run backend-test

backend-run:
	go run ./backend/cmd/emule-aws

backend-test:
	cd backend && go test ./...
