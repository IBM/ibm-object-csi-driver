package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRClonePopulateArgsSlice_Success(t *testing.T) {
	args := RCloneArgs{
		AllowOther: "true",
	}

	resp, err := args.PopulateArgsSlice(testBucket, testTargetPath)
	assert.NoError(t, err)
	expectedVal := []string{"mount", testBucket, testTargetPath, "--allow-other=true"}
	assert.Equal(t, expectedVal, resp)
}

func TestRClonePopulateArgsSlice_MultiThreadCutoff(t *testing.T) {
	args := RCloneArgs{
		MultiThreadCutoff: "256M",
	}

	resp, err := args.PopulateArgsSlice(testBucket, testTargetPath)
	assert.NoError(t, err)
	expectedVal := []string{"mount", testBucket, testTargetPath, "--multi-thread-cutoff=256M"}
	assert.Equal(t, expectedVal, resp)
}

func TestRCloneValidate_Success(t *testing.T) {
	FileExists = func(path string) (bool, error) {
		return true, nil
	}

	args := RCloneArgs{}
	err := args.Validate(testTargetPath)
	assert.NoError(t, err)
}

func TestRCloneValidate_PathValidatorFailed(t *testing.T) {
	args := RCloneArgs{}
	err := args.Validate("invalid-path")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "bad value for target path")
}

func TestRCloneValidate_InvalidS3FSParamValues(t *testing.T) {
	fields := []string{
		"AllowOther",
		"AsyncRead",
		"Daemon",
		"DirectIO",
		"NoModificationTime",
		"ReadOnly",
		"VfsRefresh",
		"WriteBackCache",
	}
	for _, f := range fields {
		args := RCloneArgs{}

		val := reflect.ValueOf(&args).Elem().FieldByName(f)
		val.SetString("invalid-value")
		err := args.Validate(testTargetPath)
		assert.Error(t, err)
	}
}

func TestRCloneValidate_FailedToCheckPasswordFile(t *testing.T) {
	FileExists = func(path string) (bool, error) {
		return false, errors.New("error")
	}
	args := RCloneArgs{}
	err := args.Validate(testTargetPath)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error checking rclone config file existence")
}

func TestRCloneValidate_PasswordFileNotFound(t *testing.T) {
	FileExists = func(path string) (bool, error) {
		return false, nil
	}

	args := RCloneArgs{}

	err := args.Validate(testTargetPath)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rclone config file not found")
}

func TestRClonePopulateArgsSlice_MaxConnections(t *testing.T) {
	args := RCloneArgs{
		MaxConnections: "20",
	}

	resp, err := args.PopulateArgsSlice(testBucket, testTargetPath)
	assert.NoError(t, err)
	expectedVal := []string{"mount", testBucket, testTargetPath, "--max-connections=20"}
	assert.Equal(t, expectedVal, resp)
}

// --- No free-form pass-through (HackerOne 4177625) ---

// The worker has no add-mount-param key: the strict decoder rejects it, so a
// request cannot pass flags that RCloneArgs does not declare.
func TestRCloneParse_UnknownKeysRejected(t *testing.T) {
	for _, body := range []string{
		`{"add-mount-param":"--rc,--rc-no-auth"}`,
		`{"allow-other":"true","add-mount-param":"--transfers=4"}`,
		`{"rc":"true"}`,
		`{"rc-no-auth":"true"}`,
		`{"rc-addr":"0.0.0.0:5572"}`,
		`{"password-command":"sh"}`,
		`{"fuse-flag":"x"}`,
		`{"s3-endpoint":"http://evil"}`,
	} {
		var args RCloneArgs
		err := strictDecodeForUnknownFields(json.RawMessage(body), &args)
		assert.Error(t, err, body)
	}
}

func TestRCloneParse_KnownKeysAccepted(t *testing.T) {
	var args RCloneArgs
	err := strictDecodeForUnknownFields(json.RawMessage(`{"allow-other":"true","vfs-cache-mode":"writes"}`), &args)
	assert.NoError(t, err)
	assert.Equal(t, "true", args.AllowOther)
	assert.Equal(t, "writes", args.VfsCacheMode)
}

func TestRCloneArgs_NoAddMountParamField(t *testing.T) {
	_, found := reflect.TypeOf(RCloneArgs{}).FieldByName("AddMountParam")
	assert.False(t, found)
	assert.NotContains(t, jsonFieldNames(RCloneArgs{}), "add-mount-param")
}

func TestValidateRcloneConfigFile(t *testing.T) {
	origRead := ReadConfigFile
	defer func() { ReadConfigFile = origRead }()

	// Valid config
	ReadConfigFile = func(path string) ([]byte, error) {
		return []byte("[ibmcos]\ntype = s3\nprovider = IBMCOS\nendpoint = https://s3.example.com\n"), nil
	}
	err := validateRcloneConfigFile("/fake/rclone.conf")
	assert.NoError(t, err)

	// Invalid: type = local (HackerOne #4135843)
	ReadConfigFile = func(path string) ([]byte, error) {
		return []byte("[ibmcos]\ntype = s3\nprovider = IBMCOS\ntype = local\n"), nil
	}
	err = validateRcloneConfigFile("/fake/rclone.conf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only 's3' is permitted")

	// Invalid: section is [local]
	ReadConfigFile = func(path string) ([]byte, error) {
		return []byte("[local]\ntype = local\n"), nil
	}
	err = validateRcloneConfigFile("/fake/rclone.conf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only [ibmcos] is permitted")

	// Invalid: duplicate type = s3
	ReadConfigFile = func(path string) ([]byte, error) {
		return []byte("[ibmcos]\ntype = s3\ntype = s3\n"), nil
	}
	err = validateRcloneConfigFile("/fake/rclone.conf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly 1 'type = s3' entry")
}

// The worker must declare a typed field for every flag the driver may send.
// This is the driver's rcloneServerKnownFlags set (pkg/mounter/mounter-rclone.go)
// plus the flags the driver sets itself in formulateMountOptions. A flag missing
// here would make the strict decoder reject the whole mount request.
func TestRCloneArgs_DeclaresEveryDriverFlag(t *testing.T) {
	driverFlags := []string{
		// set by the driver only, never accepted from a Secret's mountOptions
		"allow-other", "config", "daemon", "gid", "read-only", "uid",
		"log-file",   // user-settable, not validated
		"allow-root", // user-settable, boolean-validated
		// VFS cache and read/write behavior
		"vfs-cache-mode", "vfs-cache-max-age", "vfs-cache-max-size", "vfs-cache-min-free-space",
		"vfs-cache-poll-interval", "vfs-write-back", "vfs-write-wait", "vfs-read-wait", "vfs-read-ahead",
		"vfs-read-chunk-size", "vfs-read-chunk-size-limit", "vfs-read-chunk-streams", "vfs-refresh",
		"vfs-fast-fingerprint", "vfs-case-insensitive", "vfs-block-norm-dupes", "vfs-used-is-size",
		"vfs-disk-space-total-size", "vfs-handle-caching", "dir-cache-time", "poll-interval",
		"no-modtime", "no-checksum", "no-seek", "umask",
		// FUSE / mount behavior
		"attr-timeout", "async-read", "write-back-cache", "direct-io", "max-read-ahead",
		"default-permissions", "mount-case-insensitive", "daemon-timeout", "daemon-wait",
		// Performance and transfers
		"transfers", "checkers", "buffer-size", "max-buffer-memory", "multi-thread-cutoff",
		"multi-thread-streams", "multi-thread-chunk-size", "multi-thread-write-buffer-size", "use-mmap",
		"bwlimit", "bwlimit-file", "tpslimit", "tpslimit-burst", "max-connections",
		// Timeouts and retries
		"timeout", "contimeout", "expect-continue-timeout", "retries", "low-level-retries", "retries-sleep",
		// Logging verbosity
		"log-level", "use-json-log",
		// Listing / HTTP behavior
		"fast-list", "use-server-modtime", "no-gzip-encoding", "disable-http2",
		"disable-http-keep-alives", "no-unicode-normalization",
	}
	fields := jsonFieldNames(RCloneArgs{})
	for _, f := range driverFlags {
		assert.Contains(t, fields, f, "RCloneArgs has no field for %s", f)
	}
	assert.Len(t, fields, len(driverFlags), "RCloneArgs has a field the driver never sends")
}

func TestRClonePopulateArgsSlice_NewFlags(t *testing.T) {
	args := RCloneArgs{
		Transfers: "8", Checkers: "16", BufferSize: "32M", Timeout: "10m", ContTimeout: "2m",
		Retries: "5", LowLevelRetries: "5", BwLimit: "100M", FastList: "true", MaxConnections: "20",
	}
	resp, err := args.PopulateArgsSlice(testBucket, testTargetPath)
	assert.NoError(t, err)
	assert.Equal(t, []string{"mount", testBucket, testTargetPath}, resp[:3])
	assert.ElementsMatch(t, []string{
		"--transfers=8", "--checkers=16", "--buffer-size=32M", "--timeout=10m", "--contimeout=2m",
		"--retries=5", "--low-level-retries=5", "--bwlimit=100M", "--fast-list=true", "--max-connections=20",
	}, resp[3:])
}

// The worker still has no free-form key.
func TestRCloneParse_StillRejectsUnknownKeys(t *testing.T) {
	for _, body := range []string{
		`{"transfers":"4","rc":"true"}`,
		`{"timeout":"5m","add-mount-param":"--rc"}`,
		`{"s3-endpoint":"http://evil"}`,
		`{"password-command":"sh"}`,
		`{"fuse-flag":"x"}`,
		`{"cache-dir":"/"}`,
	} {
		var args RCloneArgs
		assert.Error(t, strictDecodeForUnknownFields(json.RawMessage(body), &args), body)
	}
}

func TestRCloneValidate_DriverOwnedParamValidation(t *testing.T) {
	origRead := ReadConfigFile
	defer func() { ReadConfigFile = origRead }()
	ReadConfigFile = func(path string) ([]byte, error) {
		return []byte("[ibmcos]\ntype = s3\n"), nil
	}

	FileExists = func(path string) (bool, error) {
		return true, nil
	}

	// log-file is not validated: any path is accepted
	args := RCloneArgs{LogFile: "/var/log/rclone.log"}
	assert.NoError(t, args.Validate(testTargetPath))
	args = RCloneArgs{LogFile: "/tmp/custom/rclone.log"}
	assert.NoError(t, args.Validate(testTargetPath))

	// allow-root must be a boolean
	args = RCloneArgs{AllowRoot: "true"}
	assert.NoError(t, args.Validate(testTargetPath))
	args = RCloneArgs{AllowRoot: "invalid-value"}
	assert.Error(t, args.Validate(testTargetPath))

	// Valid UID / GID
	args = RCloneArgs{UID: "1000", GID: "2000"}
	assert.NoError(t, args.Validate(testTargetPath))

	// Invalid UID / GID (non-numeric / negative)
	args = RCloneArgs{UID: "abc"}
	assert.Error(t, args.Validate(testTargetPath))
	args = RCloneArgs{GID: "-1"}
	assert.Error(t, args.Validate(testTargetPath))

	// Valid ConfigPath
	args = RCloneArgs{ConfigPath: "/var/lib/coscsi-config/abc123/rclone.conf"}
	assert.NoError(t, args.Validate(testTargetPath))

	// Invalid ConfigPath (outside authorized directory or bad filename)
	args = RCloneArgs{ConfigPath: "/etc/rclone.conf"}
	assert.Error(t, args.Validate(testTargetPath))
	args = RCloneArgs{ConfigPath: "/var/lib/coscsi-config/abc123/evil.sh"}
	assert.Error(t, args.Validate(testTargetPath))

	// Valid and invalid ReadOnly
	args = RCloneArgs{ReadOnly: "true"}
	assert.NoError(t, args.Validate(testTargetPath))
	args = RCloneArgs{ReadOnly: "false"}
	assert.NoError(t, args.Validate(testTargetPath))
	args = RCloneArgs{ReadOnly: "invalid"}
	assert.Error(t, args.Validate(testTargetPath))
}
