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
		"AllowRoot",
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
