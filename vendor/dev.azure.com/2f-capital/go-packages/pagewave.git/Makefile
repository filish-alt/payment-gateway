test:
	- go test -v ./...  -count=1
migrate-up:
	- migrate -database cockroachdb://root@localhost:26257/defaultdb?sslmode=disable -path Example/schemas -verbose up
