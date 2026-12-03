# Essential Labs - Concurrency Examples

## Requirements
- Go 1.27+

## How to run
- Ensure you are in the `EssentialLabs` directory: `cd EssentialLabs`
- Run an example with `go run atomic.go`, `go run mutex.go`, `go run sem-ex.go`, or `go run signalling.go`

## Files
- `atomic.go` - Uses an atomic counter across goroutines.
- `mutex.go` - Protects a shared counter with a mutex.
- `sem-ex.go` - Uses a semaphore to limit concurrent Collatz calculations.
- `signalling.go` - Coordinates goroutines with a channel.
- `go.mod` - Go module file.

### Authors of Project
- Oliwier Jakubiec
