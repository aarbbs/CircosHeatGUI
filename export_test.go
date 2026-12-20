package main

import (
	"bytes"
	"compress/zlib"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Compare the uncompressed page and ICC streams. Compression is free to
// change between versions of Go without changing drawing operations.
func pdfStreams(t *testing.T, data []byte) [][]byte {
	t.Helper()
	var streams [][]byte
	for {
		_, start, ok := bytes.Cut(data, []byte("\nstream\n"))
		if !ok {
			break
		}
		block, rest, ok := bytes.Cut(start, []byte("endstream"))
		if !ok {
			t.Fatal("missing endstream")
		}
		z, err := zlib.NewReader(bytes.NewReader(block))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(z)
		if err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		streams = append(streams, raw)
		data = rest
	}
	if len(streams) != 2 {
		t.Fatalf("found %d PDF streams, want 2", len(streams))
	}
	return streams
}

func TestExport(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "结果.pdf")
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	src := "examples/demo.csv"
	var before []byte
	want := pdfStreams(t, read("testdata/reference/demo-aligned.pdf"))
	for i := 0; i < 2; i++ {
		if err := runCLI([]string{src, target}); err != nil {
			t.Fatal(err)
		}
		got := read(target)
		if before != nil && !bytes.Equal(got, before) {
			t.Fatal("nondeterministic export")
		}
		before = got
		for j, stream := range pdfStreams(t, got) {
			if !bytes.Equal(stream, want[j]) {
				t.Fatalf("PDF stream %d changed", j)
			}
		}
	}
	input := filepath.Join(dir, "source.pdf")
	if err := os.WriteFile(input, demo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{input, input},
		{src, target, "unexpected"},
		{filepath.Join(dir, "missing.csv"), target},
		{src, filepath.Join(dir, "bad.png")},
	} {
		if err := runCLI(args); err == nil {
			t.Errorf("accepted %q", args)
		}
		if !bytes.Equal(read(target), before) || !bytes.Equal(read(input), demo) {
			t.Fatal("failed export overwrote files")
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 2 {
		t.Fatal("unexpected files", files)
	}
}
