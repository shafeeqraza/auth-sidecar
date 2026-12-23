# Running the checks

From this checkout, run the following in PowerShell. The package parallelism limit also works on memory-constrained hosts.

```powershell
go mod verify
go test -p 1 -count=1 -json -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
go vet ./...
go build ./...
go test -p 1 -race -count=1 ./...
```

Race checks require a supported Go and C toolchain. Each row in [test.md](../test.md) identifies an executable test or subtest and its source. Run a single unit case with the package and test name in the row.

For the two-consumer suite build the candidate with `docker build -t pmf-auth-sidecar:refactor .`, set `$env:SIDECAR_IMAGE="pmf-auth-sidecar:refactor"` and run `python tests/run.py`. Keep the Notification Service checkout in the sibling directory. The harness provisions its own certificates and networks and removes them after the run.
