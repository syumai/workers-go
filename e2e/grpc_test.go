//go:build e2e

package e2e

import (
	"os/exec"
	"strconv"
	"testing"
)

// Use the example's own module so the library doesn't depend on Connect or
// protobuf. The test client only talks to the TCP trigger, never to fetch.
func TestGRPC(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping TCP Worker in short mode")
	}
	run := func(name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = "../_examples/grpc"
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", cmd.Args, err, out)
		}
	}
	run("make", "build")
	port := strconv.Itoa(freePort(t))
	t.Setenv("GRPC_PORT", port)
	startWorker(t, "grpc")
	t.Setenv("GRPC_ADDR", "127.0.0.1:"+port)
	run("go", "test", "-tags", "e2e", "-count=1", ".")
}
