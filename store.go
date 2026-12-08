package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Load reads the tab separated state file. A missing file is not an error:
// it simply means nothing has been reserved yet.
func Load(path string) (map[int]Lease, error) {
	leases := make(map[int]Lease)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return leases, nil
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		lease, err := parseLine(text)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		leases[lease.Port] = lease
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return leases, nil
}

func parseLine(text string) (Lease, error) {
	fields := strings.Split(text, "\t")
	if len(fields) != 3 {
		return Lease{}, fmt.Errorf("want port, owner and expiry, got %d fields", len(fields))
	}
	port, err := strconv.Atoi(fields[0])
	if err != nil {
		return Lease{}, fmt.Errorf("port: %w", err)
	}
	stamp, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return Lease{}, fmt.Errorf("expiry: %w", err)
	}
	return Lease{Port: port, Owner: fields[1], Expires: time.Unix(stamp, 0).UTC()}, nil
}

// Save writes the reservations through a temporary file so readers never see
// a half written state file.
func Save(path string, leases map[int]Lease) error {
	ordered := make([]Lease, 0, len(leases))
	for _, lease := range leases {
		ordered = append(ordered, lease)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Port < ordered[j].Port })

	var buf bytes.Buffer
	writer := bufio.NewWriter(&buf)
	writer.WriteString("# port\towner\texpires_unix\n")
	for _, lease := range ordered {
		fmt.Fprintf(writer, "%d\t%s\t%d\n", lease.Port, lease.Owner, lease.Expires.Unix())
	}
	if err := writer.Flush(); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".portalloc-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
