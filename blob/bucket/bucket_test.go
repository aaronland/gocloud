package bucket

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/aaronland/gocloud/blob/s3"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/memblob"
)

func TestOpenBucket(t *testing.T) {

	uris := []string{
		"file:///tmp",
		"mem://",
		// "s3://example?region=us-east-1",
		"cwd://",
		"/tmp",
	}

	for _, uri := range uris {

		ctx := context.Background()

		b, err := OpenBucket(ctx, uri)

		if err != nil {
			t.Fatalf("Failed to create bucket for '%s', %v", uri, err)
		}

		defer b.Close()

		fmt.Printf("Opened %s\n", uri)
	}
}

func TestOpenBucketPaths(t *testing.T) {

	ctx := context.Background()

	root := t.TempDir()
	t.Chdir(root)

	// Map of bucket URIs to the folder they refer to
	tests := map[string]string{
		"a#b%zz": "a#b%zz",
		"c%20d":  "c%20d",
		filepath.Join(root, "e#f") + "?no_tmp_dir=true": "e#f",
		"cwd:///g": "g",
	}

	for uri, folder := range tests {

		err := os.Mkdir(folder, 0755)

		if err != nil {
			t.Fatal(err)
		}

		b, err := OpenBucket(ctx, uri)

		if err != nil {
			t.Fatalf("Failed to create bucket for '%s', %v", uri, err)
		}

		defer b.Close()

		err = b.WriteAll(ctx, "test.txt", []byte("test"), nil)

		if err != nil {
			t.Fatalf("Failed to write to bucket for '%s', %v", uri, err)
		}

		_, err = os.Stat(filepath.Join(root, folder, "test.txt"))

		if err != nil {
			t.Fatalf("File not written to expected folder for '%s', %v", uri, err)
		}
	}

	for _, uri := range []string{"cwd://g", "cwd:g"} {

		_, err := OpenBucket(ctx, uri)

		if err == nil {
			t.Fatalf("Expected an error for '%s'", uri)
		}
	}
}
