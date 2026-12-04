package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateBucketName(t *testing.T) {
	validBuckets := []string{
		"my-bucket",
		"bucket-123",
		"my.bucket.name",
		"123-bucket",
		"balraj-cos",
		"testBucket",
		"a-b-c-1-2-3",
	}
	for _, b := range validBuckets {
		err := ValidateBucketName(b)
		assert.NoError(t, err, "expected valid bucket name: %s", b)
	}

	invalidBuckets := []string{
		"",
		"/etc",
		"../etc",
		"/node-etc",
		"etc/passwd",
		"my..bucket",
		"my.-bucket",
		"my-.bucket",
		"-leading-hyphen",
		"trailing-hyphen-",
		".leading-dot",
		"trailing-dot.",
		"ab", // < 3 chars
		"192.168.1.1",
		"this-bucket-name-is-way-too-long-and-exceeds-the-maximum-sixty-three-characters-limit",
	}
	for _, b := range invalidBuckets {
		err := ValidateBucketName(b)
		assert.Error(t, err, "expected invalid bucket name: %s", b)
	}
}

func TestValidateObjectPath(t *testing.T) {
	validPaths := []string{
		"",
		"folder",
		"/folder",
		"sub/folder",
		"path/to/my/file.txt",
		"images/2026/test.png",
		"a..b/c",
		"..a/b",
		"a/b..",
	}
	for _, p := range validPaths {
		err := ValidateObjectPath(p)
		assert.NoError(t, err, "expected valid object path: %s", p)
	}

	invalidPaths := []string{
		"..",
		"../etc",
		"folder/../../etc",
		"folder/../",
		"/../etc",
		"path\x00withnull",
	}
	for _, p := range invalidPaths {
		err := ValidateObjectPath(p)
		assert.Error(t, err, "expected invalid object path: %s", p)
	}
}
