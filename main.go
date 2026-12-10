package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		os.Exit(1)
	}
}

func defaultOwner() string {
	if user := os.Getenv("USER"); user != "" {
		return user
	}
	return "local"
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("portalloc", flag.ContinueOnError)
	fs.SetOutput(out)
	rangeSpec := fs.String("range", "9000-9100", "inclusive port range")
	ttlSpec := fs.String("lease", "60s", "reservation lifetime")
	statePath := fs.String("state", "portalloc.state", "reservation file")
	owner := fs.String("owner", defaultOwner(), "name recorded on the lease")
	releasePort := fs.Int("release", 0, "free this port instead of allocating")
	list := fs.Bool("list", false, "print active reservations and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}

	now := time.Now()
	leases, err := Load(*statePath)
	if err != nil {
		return err
	}
	if *list {
		for _, lease := range Active(leases, now) {
			fmt.Fprintf(out, "%d\t%s\t%s\n", lease.Port, lease.Owner, lease.Expires.UTC().Format(time.RFC3339))
		}
		return nil
	}
	if *releasePort != 0 {
		if err := Release(leases, *releasePort, *owner, now); err != nil {
			return err
		}
		return Save(*statePath, leases)
	}
	low, high, err := ParseRange(*rangeSpec)
	if err != nil {
		return err
	}
	ttl, err := ParseTTL(*ttlSpec)
	if err != nil {
		return err
	}
	lease, err := Allocate(leases, low, high, *owner, ttl, now)
	if err != nil {
		return err
	}
	if err := Save(*statePath, leases); err != nil {
		return err
	}
	fmt.Fprintf(out, "%d\n", lease.Port)
	return nil
}
