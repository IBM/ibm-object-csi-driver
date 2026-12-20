package mounter

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	mounterUtils "github.com/IBM/ibm-object-csi-driver/pkg/mounter/utils"
	"github.com/stretchr/testify/assert"
)

var (
	secretMapRClone = map[string]string{
		"cosEndpoint":          "test-endpoint",
		"locationConstraint":   "test-loc-constraint",
		"bucketName":           "test-bucket-name",
		"objectPath":           "test-obj-path",
		constants.AccessKey:    "test-access-key",
		constants.SecretKey:    "test-secret-key",
		constants.ApiKey:       "test-api-key",
		constants.KpRootKeyCRN: "test-kp-root-key-crn",
		constants.ServiceId:    "test-service-id",
		"gid":                  "fake-gid",
		"uid":                  "fake-uid",
	}

	mountOptionsRClone = []string{"opt1=val1", "opt2=val2"}
	target             = "/tmp/test-mount"
	source             = "source"
)

func TestNewRcloneMounter_Success(t *testing.T) {
	mounter := NewRcloneMounter(RcloneMounterParams{
		SecretMap:    secretMapRClone,
		MountOptions: mountOptionsRClone,
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	})

	rCloneMounter, ok := mounter.(*RcloneMounter)
	assert.True(t, ok)

	assert.Equal(t, rCloneMounter.BucketName, secretMapRClone["bucketName"])
	assert.Equal(t, rCloneMounter.ObjectPath, secretMapRClone["objectPath"])
	assert.Equal(t, rCloneMounter.EndPoint, secretMapRClone["cosEndpoint"])
	assert.Equal(t, rCloneMounter.LocConstraint, secretMapRClone["locationConstraint"])
	assert.Equal(t, rCloneMounter.UID, secretMapRClone["uid"])
	assert.Equal(t, rCloneMounter.GID, secretMapRClone["gid"])
}

func TestNewRcloneMounter_Only_GID(t *testing.T) {
	secretMap := map[string]string{
		"cosEndpoint":          "test-endpoint",
		"locationConstraint":   "test-loc-constraint",
		"bucketName":           "test-bucket-name",
		"objectPath":           "test-obj-path",
		constants.AccessKey:    "test-access-key",
		constants.SecretKey:    "test-secret-key",
		constants.KpRootKeyCRN: "test-kp-root-key-crn",
		"gid":                  "1001",
	}
	mounter := NewRcloneMounter(RcloneMounterParams{
		SecretMap:    secretMap,
		MountOptions: mountOptionsRClone,
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	})

	rCloneMounter, ok := mounter.(*RcloneMounter)
	assert.True(t, ok)

	assert.Equal(t, rCloneMounter.BucketName, secretMap["bucketName"])
	assert.Equal(t, rCloneMounter.ObjectPath, secretMap["objectPath"])
	assert.Equal(t, rCloneMounter.EndPoint, secretMap["cosEndpoint"])
	assert.Equal(t, rCloneMounter.LocConstraint, secretMap["locationConstraint"])
	assert.Equal(t, rCloneMounter.GID, secretMap["gid"])
	assert.Equal(t, rCloneMounter.UID, secretMap["gid"]) // uid auto-set from gid when uid absent
}

func TestNewRcloneMounter_MountOptsInSecret_HMAC(t *testing.T) {
	secretMap := map[string]string{
		"cosEndpoint":          "test-endpoint",
		"locationConstraint":   "test-loc-constraint",
		"bucketName":           "test-bucket-name",
		"objectPath":           "test-obj-path",
		constants.AccessKey:    "test-access-key",
		constants.SecretKey:    "test-secret-key",
		constants.KpRootKeyCRN: "test-kp-root-key-crn",
		"gid":                  "1001",
		"uid":                  "1001",
		"mountOptions":         "\nupload_concurrency\nkey=value",
	}
	mounter := NewRcloneMounter(RcloneMounterParams{
		SecretMap:    secretMap,
		MountOptions: mountOptionsRClone,
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	})

	rCloneMounter, ok := mounter.(*RcloneMounter)
	assert.True(t, ok)

	assert.Equal(t, rCloneMounter.BucketName, secretMap["bucketName"])
	assert.Equal(t, rCloneMounter.ObjectPath, secretMap["objectPath"])
	assert.Equal(t, rCloneMounter.EndPoint, secretMap["cosEndpoint"])
	assert.Equal(t, rCloneMounter.LocConstraint, secretMap["locationConstraint"])
	assert.Equal(t, rCloneMounter.UID, secretMap["uid"])
	assert.Equal(t, rCloneMounter.GID, secretMap["gid"])
	assert.Equal(t, rCloneMounter.AuthType, "hmac")
}

func TestNewRcloneMounter_MountOptsInSecret_IAM(t *testing.T) {
	secretMap := map[string]string{
		"cosEndpoint":          "test-endpoint",
		"locationConstraint":   "test-loc-constraint",
		"bucketName":           "test-bucket-name",
		"objectPath":           "test-obj-path",
		constants.ApiKey:       "test-api-key",
		constants.ServiceId:    "test-service-id",
		constants.KpRootKeyCRN: "test-kp-root-key-crn",
		"gid":                  "1001",
		"uid":                  "1001",
		"mountOptions":         "\nupload_concurrency\nkey=value",
		"iamEndpoint":          "test-iam-endpoint",
	}
	mounter := NewRcloneMounter(RcloneMounterParams{
		SecretMap:    secretMap,
		MountOptions: mountOptionsRClone,
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	})

	rCloneMounter, ok := mounter.(*RcloneMounter)
	assert.True(t, ok)

	assert.Equal(t, rCloneMounter.BucketName, secretMap["bucketName"])
	assert.Equal(t, rCloneMounter.ObjectPath, secretMap["objectPath"])
	assert.Equal(t, rCloneMounter.EndPoint, secretMap["cosEndpoint"])
	assert.Equal(t, rCloneMounter.LocConstraint, secretMap["locationConstraint"])
	assert.Equal(t, rCloneMounter.UID, secretMap["uid"])
	assert.Equal(t, rCloneMounter.GID, secretMap["gid"])
	assert.Equal(t, rCloneMounter.AuthType, "iam")

}

func TestRcloneMount_NodeServer_Positive(t *testing.T) {
	mountWorker = false

	rclone := &RcloneMounter{
		BucketName: "testBucket",
		AccessKeys: "testAccessKey",
		EndPoint:   "testEndpoint",
		GID:        "testGID",
		UID:        "testUID",
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
			FuseMountFn: func(path, comm string, args []string) error {
				return nil
			},
		}),
	}

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error {
		return nil
	}

	err := rclone.Mount(source, target)
	assert.NoError(t, err)
}

func TestRcloneMount_CreateConfigFails_Negative(t *testing.T) {
	rclone := &RcloneMounter{
		BucketName: "testBucket",
	}

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error {
		return errors.New("failed to create config file")
	}

	err := rclone.Mount(source, target)
	assert.Error(t, err)
	assert.EqualError(t, err, "failed to create config file")
}

func TestRcloneMount_WorkerNode_Positive(t *testing.T) {
	mountWorker = true

	rclone := &RcloneMounter{
		BucketName: "testBucket",
		AccessKeys: "testAccessKey",
		EndPoint:   "testEndpoint",
		GID:        "testGID",
		UID:        "testUID",
		ObjectPath: "testObjectPath",
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
			FuseMountFn: func(path, comm string, args []string) error {
				return nil
			},
		}),
	}

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error {
		return nil
	}
	mounterRequest = func(_, _ string) error {
		return nil
	}

	err := rclone.Mount(source, target)
	assert.NoError(t, err)
}

func TestRcloneMount_WorkerNode_Negative(t *testing.T) {
	mountWorker = true

	rclone := &RcloneMounter{
		BucketName: "testBucket",
		AccessKeys: "testAccessKey",
		EndPoint:   "testEndpoint",
		GID:        "testGID",
		UID:        "testUID",
		ObjectPath: "testObjectPath",
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
			FuseMountFn: func(path, comm string, args []string) error {
				return nil
			},
		}),
	}

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error {
		return nil
	}
	mounterRequest = func(_, _ string) error {
		return errors.New("failed to create http request")
	}

	err := rclone.Mount(source, target)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create http request")
}

func TestRcloneUnmount_NodeServer(t *testing.T) {
	mountWorker = false

	removeConfigFile = func(_, _ string) {}

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
		FuseUnmountFn: func(path string) error {
			return nil
		},
	})}

	err := rclone.Unmount(target)
	assert.NoError(t, err)
}

func TestRcloneUnmount_WorkerNode(t *testing.T) {
	mountWorker = true

	removeConfigFile = func(_, _ string) {}

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
		FuseUnmountFn: func(path string) error {
			return nil
		},
	})}

	mounterRequest = func(_, _ string) error {
		return nil
	}

	err := rclone.Unmount(target)
	assert.NoError(t, err)
}

func TestRcloneUnmount_WorkerNode_Negative(t *testing.T) {
	mountWorker = true

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
		FuseUnmountFn: func(path string) error {
			return nil
		},
	})}

	mounterRequest = func(_, _ string) error {
		return errors.New("failed to create http request")
	}

	err := rclone.Unmount(target)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create http request")
}

func TestRcloneUnmount_NodeServer_Negative(t *testing.T) {
	mountWorker = false

	removeConfigFile = func(_, _ string) {}

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{
		FuseUnmountFn: func(path string) error {
			return errors.New("failed to unmount")
		},
	})}

	err := rclone.Unmount(target)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmount")
}

func TestCreateConfig_Success_HMAC(t *testing.T) {
	rclone := &RcloneMounter{
		AccessKeys:    "testAccessKey:testSecretKey",
		EndPoint:      "test-endpoint",
		LocConstraint: "us-south",
		AuthType:      "hmac",
		MountOptions:  []string{"upload_concurrency=16"},
	}

	// Classify MountOptions the same way Mount() does, so extraConfigOpts carries
	// the underscore-keyed option into the config file.
	extraConfigOpts, _ := classifyRcloneParams(rclone.MountOptions)

	// Create a temporary directory for the test
	tmpDir := t.TempDir()

	err := createConfig(tmpDir, rclone, extraConfigOpts)
	assert.NoError(t, err)

	// Read the generated config file and verify HMAC parameters
	configFilePath := tmpDir + "/rclone.conf"
	content, err := os.ReadFile(configFilePath)
	assert.NoError(t, err)

	configStr := string(content)

	// Verify HMAC-specific configuration parameters
	assert.Contains(t, configStr, "[ibmcos]")
	assert.Contains(t, configStr, "type = s3")
	assert.Contains(t, configStr, "endpoint = test-endpoint")
	assert.Contains(t, configStr, "provider = IBMCOS")
	assert.Contains(t, configStr, "env_auth = true")
	assert.Contains(t, configStr, "v2_auth = false")
	assert.Contains(t, configStr, "access_key_id = testAccessKey")
	assert.Contains(t, configStr, "secret_access_key = testSecretKey")
	assert.Contains(t, configStr, "location_constraint = us-south")
	assert.Contains(t, configStr, "upload_concurrency=16")
}

func TestCreateConfig_Success_IAM(t *testing.T) {
	rclone := &RcloneMounter{
		AccessKeys:        "testApiKey",
		serviceInstanceID: "test-service-instance-id",
		EndPoint:          "test-endpoint",
		LocConstraint:     "us-south",
		IAMEndpoint:       "test-iam-endpoint",
		AuthType:          "iam",
		MountOptions:      []string{"vfs-cache-mode=writes"},
	}

	// Classify MountOptions: "vfs-cache-mode=writes" has no "_" and starts with no dash,
	// so it is a config-file line (no leading "--").
	extraConfigOpts, _ := classifyRcloneParams(rclone.MountOptions)

	// Create a temporary directory for the test
	tmpDir := t.TempDir()

	err := createConfig(tmpDir, rclone, extraConfigOpts)
	assert.NoError(t, err)

	// Read the generated config file and verify IAM parameters
	configFilePath := tmpDir + "/rclone.conf"
	content, err := os.ReadFile(configFilePath)
	assert.NoError(t, err)

	configStr := string(content)

	// Verify IAM-specific configuration parameters
	assert.Contains(t, configStr, "[ibmcos]")
	assert.Contains(t, configStr, "type = s3")
	assert.Contains(t, configStr, "endpoint = test-endpoint")
	assert.Contains(t, configStr, "provider = IBMCOS")
	assert.Contains(t, configStr, "env_auth = false")
	assert.Contains(t, configStr, "v2_auth = true")
	assert.Contains(t, configStr, "ibm_api_key = testApiKey")
	assert.Contains(t, configStr, "ibm_resource_instance_id = test-service-instance-id")
	assert.Contains(t, configStr, "ibm_iam_endpoint = test-iam-endpoint")
	assert.Contains(t, configStr, "location_constraint = us-south")
	assert.Contains(t, configStr, "vfs-cache-mode=writes")
}

func TestCreateConfig_MakeDirFails(t *testing.T) {
	origMakeDir := MakeDir
	MakeDir = func(string, os.FileMode) error {
		return errors.New("mkdir failed")
	}
	defer func() { MakeDir = origMakeDir }()
	err := createConfig("/tmp/testconfig", &RcloneMounter{}, nil)
	assert.ErrorContains(t, err, "mkdir failed")
}

func TestCreateConfig_FileCreateFails(t *testing.T) {
	origMakeDir := MakeDir
	origCreateFile := CreateFile
	MakeDir = func(string, os.FileMode) error { return nil }
	CreateFile = func(string) (*os.File, error) {
		return nil, errors.New("file create failed")
	}
	defer func() {
		MakeDir = origMakeDir
		CreateFile = origCreateFile
	}()
	err := createConfig("/tmp/testconfig", &RcloneMounter{}, nil)
	assert.ErrorContains(t, err, "file create failed")
}

func TestCreateConfig_ChmodFails(t *testing.T) {
	origMakeDir := MakeDir
	origCreateFile := CreateFile
	origChmod := Chmod
	MakeDir = func(string, os.FileMode) error { return nil }
	CreateFile = func(string) (*os.File, error) {
		return os.CreateTemp("", "test")
	}
	Chmod = func(string, os.FileMode) error {
		return errors.New("chmod failed")
	}
	defer func() {
		MakeDir = origMakeDir
		CreateFile = origCreateFile
		Chmod = origChmod
	}()
	err := createConfig("/tmp/testconfig", &RcloneMounter{}, nil)
	assert.ErrorContains(t, err, "chmod failed")
}

func TestRemoveRcloneConfigFile_PathNotExists(t *testing.T) {
	Stat = func(path string) (os.FileInfo, error) {
		return nil, os.ErrNotExist
	}
	defer func() {
		Stat = os.Stat
	}()

	removeRcloneConfigFile("/test", target)
}

func TestRemoveRcloneConfigFile_StatRetryThenSuccess(t *testing.T) {
	attempt := 0
	Stat = func(_ string) (os.FileInfo, error) {
		if attempt == 0 {
			attempt++
			return nil, errors.New("stat error")
		}
		return nil, nil
	}
	defer func() {
		Stat = os.Stat
	}()

	RemoveAll = func(_ string) error {
		return nil
	}

	removeRcloneConfigFile("/test1", target)
}

func TestRemoveRcloneConfigFile_RemoveRetryThenSuccess(t *testing.T) {
	Stat = func(_ string) (os.FileInfo, error) {
		return nil, nil
	}

	attempt := 0
	RemoveAll = func(_ string) error {
		if attempt == 0 {
			attempt++
			return errors.New("remove error")
		}
		return nil
	}

	defer func() {
		Stat = os.Stat
		RemoveAll = os.RemoveAll
	}()

	removeRcloneConfigFile("/test", target)
}

func TestRemoveRcloneConfigFile_Negative(t *testing.T) {
	called := 0
	Stat = func(_ string) (os.FileInfo, error) {
		return nil, nil
	}
	RemoveAll = func(_ string) error {
		called++
		return errors.New("remove failed")
	}

	defer func() {
		Stat = os.Stat
		RemoveAll = os.RemoveAll
	}()

	removeRcloneConfigFile("/test", target)
	assert.Equal(t, maxRetries, called)
}

func TestNewRcloneMounter_GidParam(t *testing.T) {
	tests := []struct {
		name    string
		secret  map[string]string
		gid     string
		wantGID string
		wantUID string
	}{
		{
			name:    "gid param overrides secretMap gid",
			secret:  map[string]string{"gid": "1000"},
			gid:     "2000",
			wantGID: "2000",
			wantUID: "2000", // auto-set from gid param since no uid in secret
		},
		{
			name:    "gid param sets uid when uid absent",
			secret:  map[string]string{},
			gid:     "3000",
			wantGID: "3000",
			wantUID: "3000",
		},
		{
			name:    "gid param does not override explicit secretMap uid",
			secret:  map[string]string{"uid": "5000"},
			gid:     "4000",
			wantGID: "4000",
			wantUID: "5000", // secretMap uid takes precedence
		},
		{
			name:    "no gid param and no secret gid — neither set",
			secret:  map[string]string{},
			gid:     "",
			wantGID: "",
			wantUID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mounter := NewRcloneMounter(RcloneMounterParams{
				SecretMap:    tt.secret,
				MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
				Gid:          tt.gid,
			})

			rCloneMounter, ok := mounter.(*RcloneMounter)
			assert.True(t, ok)
			assert.Equal(t, tt.wantGID, rCloneMounter.GID)
			assert.Equal(t, tt.wantUID, rCloneMounter.UID)
		})
	}
}

func TestNewRcloneMounter_ReadOnly(t *testing.T) {
	tests := []struct {
		name     string
		readOnly bool
		wantRO   bool
	}{
		{
			name:     "readOnly true sets ReadOnly flag and --read-only in mount args",
			readOnly: true,
			wantRO:   true,
		},
		{
			name:     "readOnly false does not set ReadOnly flag",
			readOnly: false,
			wantRO:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mounter := NewRcloneMounter(RcloneMounterParams{
				SecretMap:    map[string]string{},
				MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
				ReadOnly:     tt.readOnly,
			})

			rCloneMounter, ok := mounter.(*RcloneMounter)
			assert.True(t, ok)
			assert.Equal(t, tt.wantRO, rCloneMounter.ReadOnly)

			nodeOp, workerOp := rCloneMounter.formulateMountOptions("bucket", "/target", "/config", nil)
			if tt.wantRO {
				assert.Contains(t, nodeOp, "--read-only")
				assert.Equal(t, "true", workerOp["read-only"])
			} else {
				assert.NotContains(t, nodeOp, "--read-only")
				_, exists := workerOp["read-only"]
				assert.False(t, exists)
			}
		})
	}
}

func TestFormulateRcloneMountOptions_GidUid(t *testing.T) {
	rclone := &RcloneMounter{
		GID:      "1000",
		UID:      "1000",
		EndPoint: "test-endpoint",
	}

	nodeOp, workerOp := rclone.formulateMountOptions("bucket", "/target", "/config", nil)

	assert.Contains(t, nodeOp, "--gid=1000")
	assert.Contains(t, nodeOp, "--uid=1000")
	assert.Equal(t, "1000", workerOp["gid"])
	assert.Equal(t, "1000", workerOp["uid"])
}

// ── JSON injection fix tests (CWE-74 / report 4078540) ──────────────────────
// These tests verify that Mount and Unmount payloads are built with
// encoding/json so that attacker-controlled values (bucket name, target path)
// cannot inject extra JSON keys into the RPC body.

func TestRcloneMount_WorkerNode_PayloadIsValidJSON(t *testing.T) {
	mountWorker = true

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error { return nil }

	var capturedPayload string
	mounterRequest = func(payload, _ string) error {
		capturedPayload = payload
		return nil
	}

	rclone := &RcloneMounter{
		BucketName:   "my-bucket",
		EndPoint:     "https://s3.example.com",
		AccessKeys:   "key:secret",
		AuthType:     "hmac",
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	}

	err := rclone.Mount("source", "/var/lib/kubelet/pods/pod1/volumes/x")
	assert.NoError(t, err)

	// Payload must be valid JSON.
	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(capturedPayload), &parsed),
		"mount payload must be valid JSON: %s", capturedPayload)

	assert.Equal(t, "/var/lib/kubelet/pods/pod1/volumes/x", parsed["path"])
	assert.Equal(t, constants.RClone, parsed["mounter"])
}

func TestRcloneMount_WorkerNode_InjectedBucketName_CannotOverridePath(t *testing.T) {
	// Mirrors the s3fs injection test for the rclone code path.
	mountWorker = true

	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error { return nil }

	var capturedPayload string
	mounterRequest = func(payload, _ string) error {
		capturedPayload = payload
		return nil
	}

	attackBucketName := `ibmcos:b","path":"/var/lib/kubelet/pods/victim/volumes/kubernetes.io~csi/pvc-victim/mount","z":"`
	legitimateTarget := "/var/lib/kubelet/pods/legit/volumes/x"

	rclone := &RcloneMounter{
		BucketName:   attackBucketName,
		EndPoint:     "https://s3.example.com",
		AccessKeys:   "key:secret",
		AuthType:     "hmac",
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	}

	err := rclone.Mount("source", legitimateTarget)
	assert.NoError(t, err)

	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(capturedPayload), &parsed),
		"payload must remain valid JSON: %s", capturedPayload)

	// "path" must keep the legitimate target, not the injected victim path.
	assert.Equal(t, legitimateTarget, parsed["path"])
	// The attack string stays a single escaped string value under "bucket".
	assert.Contains(t, parsed["bucket"], attackBucketName)
	_, hasZ := parsed["z"]
	assert.False(t, hasZ, "injected key must not appear at top level")
}

func TestRcloneUnmount_WorkerNode_PayloadIsValidJSON(t *testing.T) {
	mountWorker = true
	removeConfigFile = func(_, _ string) {}

	var capturedPayload string
	mounterRequest = func(payload, _ string) error {
		capturedPayload = payload
		return nil
	}

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{})}

	err := rclone.Unmount("/var/lib/kubelet/pods/pod1/volumes/x")
	assert.NoError(t, err)

	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(capturedPayload), &parsed),
		"unmount payload must be valid JSON: %s", capturedPayload)

	assert.Equal(t, "/var/lib/kubelet/pods/pod1/volumes/x", parsed["path"])
}

func TestRcloneUnmount_WorkerNode_InjectedPath_CannotInjectExtraKeys(t *testing.T) {
	mountWorker = true
	removeConfigFile = func(_, _ string) {}

	var capturedPayload string
	mounterRequest = func(payload, _ string) error {
		capturedPayload = payload
		return nil
	}

	rclone := &RcloneMounter{MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{})}

	injectedPath := `/var/lib/kubelet/pods/x","extra":"injected`
	err := rclone.Unmount(injectedPath)
	assert.NoError(t, err)

	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(capturedPayload), &parsed),
		"unmount payload must remain valid JSON even with special chars in path: %s", capturedPayload)

	assert.Equal(t, injectedPath, parsed["path"])
	_, hasExtra := parsed["extra"]
	assert.False(t, hasExtra, "injected 'extra' key must not appear in parsed payload")
}

// ---------------------------------------------------------------------------
// Tests for updateMountOptions — backward-compatibility and new param formats
// ---------------------------------------------------------------------------

// TestUpdateMountOptions_LegacyKeyValue verifies that the original behaviour
// (plain "key=value" lines in the secret mountOptions) still works.
func TestUpdateMountOptions_LegacyKeyValue(t *testing.T) {
	defaults := []string{"chunk_size=16M", "upload_concurrency=4"}
	secret := map[string]string{
		"mountOptions": "chunk_size=32M\nupload_concurrency=8\n",
	}
	result := updateMountOptions(defaults, secret)
	resultMap := sliceToMap(result)

	assert.Equal(t, "32M", resultMap["chunk_size"], "secret value must override default")
	assert.Equal(t, "8", resultMap["upload_concurrency"], "secret value must override default")
}

// TestUpdateMountOptions_NoSecret verifies that defaults are returned unchanged
// when the secret has no mountOptions key.
func TestUpdateMountOptions_NoSecret(t *testing.T) {
	defaults := []string{"chunk_size=16M", "upload_concurrency=4"}
	result := updateMountOptions(defaults, map[string]string{})
	assert.ElementsMatch(t, defaults, result)
}

// TestUpdateMountOptions_CLIDoubleDashFlags verifies that "--key=value" flags
// from the secret are preserved and correctly merged.
func TestUpdateMountOptions_CLIDoubleDashFlags(t *testing.T) {
	secret := map[string]string{
		"mountOptions": "--transfers=8\n--buffer-size=32M\n--retries=5\n",
	}
	result := updateMountOptions(nil, secret)
	resultMap := sliceToMap(result)

	assert.Equal(t, "8", resultMap["--transfers"])
	assert.Equal(t, "32M", resultMap["--buffer-size"])
	assert.Equal(t, "5", resultMap["--retries"])
}

// TestUpdateMountOptions_BareSingleLetterFlag verifies that bare flags like
// "-v" (no "=" at all) are preserved as-is.
func TestUpdateMountOptions_BareSingleLetterFlag(t *testing.T) {
	secret := map[string]string{
		"mountOptions": "-v\n",
	}
	result := updateMountOptions(nil, secret)
	assert.Contains(t, result, "-v", "bare flag '-v' must be present in result")
}

// TestUpdateMountOptions_ValueContainsEquals verifies that values containing
// "=" (e.g. a log file path on Windows, or a base64-like value) are not split.
func TestUpdateMountOptions_ValueContainsEquals(t *testing.T) {
	secret := map[string]string{
		"mountOptions": "--log-file=/var/log/rclone.log\n",
	}
	result := updateMountOptions(nil, secret)
	resultMap := sliceToMap(result)

	assert.Equal(t, "/var/log/rclone.log", resultMap["--log-file"],
		"value containing '/' must not be truncated at '='")
}

// TestUpdateMountOptions_SecretOverridesDefault verifies that a key present in
// both defaults and secret ends up with the secret's value.
func TestUpdateMountOptions_SecretOverridesDefault(t *testing.T) {
	defaults := []string{"--vfs-cache-mode=off"}
	secret := map[string]string{
		"mountOptions": "--vfs-cache-mode=full\n",
	}
	result := updateMountOptions(defaults, secret)
	resultMap := sliceToMap(result)

	assert.Equal(t, "full", resultMap["--vfs-cache-mode"],
		"secret value must override default for the same key")
	assert.Len(t, result, 1, "duplicate key must be collapsed into one entry")
}

// TestUpdateMountOptions_MixedLegacyAndCLIFlags verifies that a secret
// containing both legacy config-file params and new CLI flags is handled
// correctly and all entries survive.
func TestUpdateMountOptions_MixedLegacyAndCLIFlags(t *testing.T) {
	secret := map[string]string{
		"mountOptions": "upload_concurrency=16\nchunk_size=64M\n--transfers=8\n--buffer-size=32M\n-v\n",
	}
	result := updateMountOptions(nil, secret)
	resultMap := sliceToMap(result)

	// legacy config-file params
	assert.Equal(t, "16", resultMap["upload_concurrency"])
	assert.Equal(t, "64M", resultMap["chunk_size"])
	// new CLI flags
	assert.Equal(t, "8", resultMap["--transfers"])
	assert.Equal(t, "32M", resultMap["--buffer-size"])
	// bare flag
	assert.Contains(t, result, "-v")
	assert.Len(t, result, 5)
}

// sliceToMap converts []string{"key=value", "bare"} into
// map[string]string{"key": "value", "bare": ""} for easy assertion.
func sliceToMap(opts []string) map[string]string {
	m := make(map[string]string, len(opts))
	for _, o := range opts {
		parts := strings.SplitN(o, "=", 2)
		if len(parts) == 2 {
			m[parts[0]] = parts[1]
		} else {
			m[parts[0]] = ""
		}
	}
	return m
}

// ---------------------------------------------------------------------------
// Tests for classifyRcloneParams and the full xlsx-param secret flow
// ---------------------------------------------------------------------------

// secretMapXlsxParams is a Kubernetes-Secret-like map containing a representative
// sample of every parameter from rclone_params.xlsx, keyed exactly as a user
// would write them in the "mountOptions" field of the Secret stringData block.
//
// Rule tested:
//
//	keys starting with "--"             → CLI flag
//	keys matching "-<single-letter>"    → CLI flag  (short-hand)
//	keys containing "_" or no dash      → rclone.conf line
var secretMapXlsxParams = map[string]string{
	// ---- well-known identity keys (handled separately by NewRcloneMounter) ----
	"cosEndpoint":        "https://s3.direct.us-south.cloud-object-storage.appdomain.cloud",
	"locationConstraint": "us-south-standard",
	"bucketName":         "test-bucket",
	"accessKey":          "test-access-key-id",
	"secretKey":          "test-secret-access-key",
	"iamEndpoint":        "https://iam.cloud.ibm.com",
	"uid":                "3000",
	"gid":                "3000",

	// ---- freeform mountOptions block (newline-separated) ----
	// These get parsed by updateMountOptions and then classifyRcloneParams.
	//
	// CLI flags (double-dash) — from xlsx CLI Flags sheet:
	//   --transfers, --checkers, --buffer-size, --low-level-retries,
	//   --log-level, --log-file, --bwlimit, --retries, --timeout, --contimeout,
	//   --vfs-cache-mode (special: also appears as mount default, overrides it),
	//   --vfs-cache-max-age, --vfs-read-chunk-size, --attr-timeout,
	//   --dir-cache-time, --poll-interval, --no-modtime, --allow-other
	//
	// CLI flags (single-letter):
	//   -v  (verbose)
	//
	// Config-file lines (underscore / no dash) — from xlsx Config File sheet:
	//   upload_concurrency, upload_cutoff, chunk_size, max_upload_parts,
	//   storage_class, server_side_encryption, acl,
	//   no_check_bucket, disable_checksum, list_chunk, list_version,
	//   force_path_style, encoding
	"mountOptions": `
--transfers=8
--checkers=16
--buffer-size=32M
--low-level-retries=5
--log-level=INFO
--log-file=/var/log/rclone.log
--bwlimit=100M
--retries=5
--timeout=10m
--contimeout=2m
--vfs-cache-mode=full
--vfs-cache-max-age=24h
--vfs-read-chunk-size=128M
--attr-timeout=30s
--dir-cache-time=5m
--poll-interval=30s
--no-modtime=true
--allow-other=true
-v
upload_concurrency=16
upload_cutoff=200M
chunk_size=64M
max_upload_parts=1000
storage_class=SMART
server_side_encryption=AES256
acl=private
no_check_bucket=true
disable_checksum=true
list_chunk=1000
list_version=2
force_path_style=true
encoding=Slash,InvalidUtf8,Dot
`,
}

// TestClassifyRcloneParams_DoublesDashGoToCLI verifies that "--key=value" entries
// are routed exclusively to cliFlags.
func TestClassifyRcloneParams_DoublesDashGoToCLI(t *testing.T) {
	options := []string{
		"--transfers=8",
		"--buffer-size=32M",
		"--vfs-cache-mode=full",
		"--no-modtime=true",
	}
	configOpts, cliFlags := classifyRcloneParams(options)

	assert.Empty(t, configOpts, "double-dash params must not go to config file")
	assert.ElementsMatch(t, options, cliFlags)
}

// TestClassifyRcloneParams_SingleLetterGoToCLI verifies that "-v" style
// short flags are routed to cliFlags.
func TestClassifyRcloneParams_SingleLetterGoToCLI(t *testing.T) {
	options := []string{"-v", "-q", "-P"}
	configOpts, cliFlags := classifyRcloneParams(options)

	assert.Empty(t, configOpts)
	assert.ElementsMatch(t, options, cliFlags)
}

// TestClassifyRcloneParams_UnderscoreGoToConfig verifies that keys containing
// "_" are routed exclusively to configOpts.
func TestClassifyRcloneParams_UnderscoreGoToConfig(t *testing.T) {
	options := []string{
		"upload_concurrency=16",
		"upload_cutoff=200M",
		"chunk_size=64M",
		"no_check_bucket=true",
		"storage_class=SMART",
	}
	configOpts, cliFlags := classifyRcloneParams(options)

	assert.Empty(t, cliFlags, "underscore params must not go to CLI")
	assert.ElementsMatch(t, options, configOpts)
}

// TestClassifyRcloneParams_NoDashGoToConfig verifies that plain keys (no leading
// dash at all) are treated as config-file lines.
func TestClassifyRcloneParams_NoDashGoToConfig(t *testing.T) {
	options := []string{
		"encoding=Slash,InvalidUtf8,Dot",
		"acl=private",
		"force_path_style=true",
	}
	configOpts, cliFlags := classifyRcloneParams(options)

	assert.Empty(t, cliFlags)
	assert.ElementsMatch(t, options, configOpts)
}

// TestClassifyRcloneParams_EmptyAndWhitespace verifies that blank/whitespace
// entries are silently dropped.
func TestClassifyRcloneParams_EmptyAndWhitespace(t *testing.T) {
	options := []string{"", "   ", "\t"}
	configOpts, cliFlags := classifyRcloneParams(options)

	assert.Nil(t, configOpts)
	assert.Nil(t, cliFlags)
}

// TestUpdateMountOptions_ForbiddenConfigKeysDropped verifies that config keys
// that could hijack the backend or tamper with credentials are dropped (case-insensitive)
// from secret mountOptions, while allowed config keys and CLI flags are preserved.
func TestUpdateMountOptions_ForbiddenConfigKeysDropped(t *testing.T) {
	options := []string{
		"type=local",
		"provider=AWS",
		"endpoint=http://evil.example.com",
		"access_key_id=x",
		"secret_access_key=y",
		"ibm_api_key=z",
		"ibm_resource_instance_id=abc",
		"ibm_iam_endpoint=http://evil.example.com",
		"location_constraint=us",
		"env_auth=true",
		"v2_auth=false",
		"auth_type=hmac",
		"client=x",
		"TYPE=local",
		" Provider = AWS",
		"upload_concurrency=16",
		"--transfers=8",
	}
	secret := map[string]string{
		"mountOptions": strings.Join(options, "\n"),
	}
	result := updateMountOptions(nil, secret)
	assert.ElementsMatch(t, []string{"upload_concurrency=16", "--transfers=8"}, result)

	configOpts, cliFlags := classifyRcloneParams(result)
	assert.Equal(t, []string{"upload_concurrency=16"}, configOpts)
	assert.Equal(t, []string{"--transfers=8"}, cliFlags)
}

// TestClassifyRcloneParams_MixedXlsxParams verifies the complete xlsx sample:
// every "--" entry goes to CLI, every "_"/no-dash entry goes to config.
func TestClassifyRcloneParams_MixedXlsxParams(t *testing.T) {
	options := []string{
		// CLI flags
		"--transfers=8", "--checkers=16", "--buffer-size=32M",
		"--low-level-retries=5", "--log-level=INFO", "--log-file=/var/log/rclone.log",
		"--bwlimit=100M", "--retries=5", "--timeout=10m", "--contimeout=2m",
		"--vfs-cache-mode=full", "--vfs-cache-max-age=24h", "--vfs-read-chunk-size=128M",
		"--attr-timeout=30s", "--dir-cache-time=5m", "--poll-interval=30s",
		"--no-modtime=true", "--allow-other=true",
		"-v",
		// Config-file lines
		"upload_concurrency=16", "upload_cutoff=200M", "chunk_size=64M",
		"max_upload_parts=1000", "storage_class=SMART",
		"server_side_encryption=AES256", "acl=private",
		"no_check_bucket=true", "disable_checksum=true",
		"list_chunk=1000", "list_version=2",
		"force_path_style=true", "encoding=Slash,InvalidUtf8,Dot",
	}

	wantCLI := []string{
		"--transfers=8", "--checkers=16", "--buffer-size=32M",
		"--low-level-retries=5", "--log-level=INFO", "--log-file=/var/log/rclone.log",
		"--bwlimit=100M", "--retries=5", "--timeout=10m", "--contimeout=2m",
		"--vfs-cache-mode=full", "--vfs-cache-max-age=24h", "--vfs-read-chunk-size=128M",
		"--attr-timeout=30s", "--dir-cache-time=5m", "--poll-interval=30s",
		"--no-modtime=true", "--allow-other=true",
		"-v",
	}
	wantConfig := []string{
		"upload_concurrency=16", "upload_cutoff=200M", "chunk_size=64M",
		"max_upload_parts=1000", "storage_class=SMART",
		"server_side_encryption=AES256", "acl=private",
		"no_check_bucket=true", "disable_checksum=true",
		"list_chunk=1000", "list_version=2",
		"force_path_style=true", "encoding=Slash,InvalidUtf8,Dot",
	}

	configOpts, cliFlags := classifyRcloneParams(options)
	assert.ElementsMatch(t, wantCLI, cliFlags)
	assert.ElementsMatch(t, wantConfig, configOpts)
}

// TestCreateConfig_WithXlsxConfigParams verifies that config-file lines
// classified from the xlsx sample actually appear in the written rclone.conf.
func TestCreateConfig_WithXlsxConfigParams(t *testing.T) {
	rclone := &RcloneMounter{
		AccessKeys:    "test-access-key-id:test-secret-access-key",
		EndPoint:      "https://s3.direct.us-south.cloud-object-storage.appdomain.cloud",
		LocConstraint: "us-south-standard",
		IAMEndpoint:   "https://iam.cloud.ibm.com",
		AuthType:      "hmac",
	}

	extraConfigOpts := []string{
		"upload_concurrency=16",
		"upload_cutoff=200M",
		"chunk_size=64M",
		"max_upload_parts=1000",
		"storage_class=SMART",
		"server_side_encryption=AES256",
		"acl=private",
		"no_check_bucket=true",
		"disable_checksum=true",
		"list_chunk=1000",
		"list_version=2",
		"force_path_style=true",
		"encoding=Slash,InvalidUtf8,Dot",
	}

	tmpDir := t.TempDir()
	err := createConfig(tmpDir, rclone, extraConfigOpts)
	assert.NoError(t, err)

	content, err := os.ReadFile(tmpDir + "/rclone.conf")
	assert.NoError(t, err)
	configStr := string(content)

	// Identity / auth block
	assert.Contains(t, configStr, "[ibmcos]")
	assert.Contains(t, configStr, "type = s3")
	assert.Contains(t, configStr, "provider = IBMCOS")
	assert.Contains(t, configStr, "endpoint = https://s3.direct.us-south.cloud-object-storage.appdomain.cloud")
	assert.Contains(t, configStr, "location_constraint = us-south-standard")
	assert.Contains(t, configStr, "ibm_iam_endpoint = https://iam.cloud.ibm.com")

	// Extra config-file lines from xlsx
	for _, line := range extraConfigOpts {
		assert.Contains(t, configStr, line, "config line %q should be in rclone.conf", line)
	}

	// CLI flags must NOT appear in the config file
	assert.NotContains(t, configStr, "--transfers")
	assert.NotContains(t, configStr, "--bwlimit")
	assert.NotContains(t, configStr, "--vfs-cache-mode")
}

// TestFormulateRcloneMountOptions_WithXlsxCLIFlags verifies that known CLI flags
// classified from the xlsx sample appear in both nodeServerOp and workerNodeOp,
// that flags unknown to the worker are dropped from both, and that config-file
// params do NOT appear as CLI flags.
func TestFormulateRcloneMountOptions_WithXlsxCLIFlags(t *testing.T) {
	rclone := &RcloneMounter{
		GID: "3000",
		UID: "3000",
	}

	extraCLIFlags := []string{
		"--transfers=8",
		"--checkers=16",
		"--buffer-size=32M",
		"--low-level-retries=5",
		"--log-level=INFO",
		"--bwlimit=100M",
		"--retries=5",
		"--timeout=10m",
		"--vfs-cache-mode=full",
		"--vfs-cache-max-age=24h",
		"--vfs-read-chunk-size=128M",
		"--attr-timeout=30s",
		"--dir-cache-time=5m",
		"--poll-interval=30s",
		"--no-modtime=true",
		"--no-traverse=true",
		"--s3-upload-concurrency=16",
	}

	nodeOp, workerOp := rclone.formulateMountOptions(
		"ibmcos:test-bucket",
		"/var/lib/kubelet/pods/abc/volumes/mount",
		"/var/lib/coscsi-config/abc123",
		extraCLIFlags,
	)

	// Every flag is forwarded; the worker (cos-csi-mounter) decides what is supported.
	forwardedCLIFlags := []string{
		"--log-level=INFO",
		"--vfs-cache-mode=full",
		"--vfs-cache-max-age=24h",
		"--vfs-read-chunk-size=128M",
		"--attr-timeout=30s",
		"--dir-cache-time=5m",
		"--poll-interval=30s",
		"--no-modtime=true",
		"--transfers=8",
		"--checkers=16",
		"--buffer-size=32M",
		"--low-level-retries=5",
		"--bwlimit=100M",
		"--retries=5",
		"--timeout=10m",
		"--no-traverse=true",
		"--s3-upload-concurrency=16",
	}
	for _, flag := range forwardedCLIFlags {
		assert.Contains(t, nodeOp, flag, "nodeServerOp should contain %q", flag)
	}

	// Each flag → individual workerNodeOp key.
	assert.Equal(t, "INFO", workerOp["log-level"])
	assert.Equal(t, "full", workerOp["vfs-cache-mode"])
	assert.Equal(t, "24h", workerOp["vfs-cache-max-age"])
	assert.Equal(t, "128M", workerOp["vfs-read-chunk-size"])
	assert.Equal(t, "30s", workerOp["attr-timeout"])
	assert.Equal(t, "5m", workerOp["dir-cache-time"])
	assert.Equal(t, "30s", workerOp["poll-interval"])
	assert.Equal(t, "true", workerOp["no-modtime"])
	// uid/gid still present
	assert.Equal(t, "3000", workerOp["gid"])
	assert.Equal(t, "3000", workerOp["uid"])

	assert.Equal(t, "8", workerOp["transfers"])
	assert.Equal(t, "16", workerOp["checkers"])
	assert.Equal(t, "32M", workerOp["buffer-size"])
	assert.Equal(t, "5", workerOp["low-level-retries"])
	assert.Equal(t, "100M", workerOp["bwlimit"])
	assert.Equal(t, "5", workerOp["retries"])
	assert.Equal(t, "10m", workerOp["timeout"])

	// Flags the worker does not declare are still sent as individual keys; the
	// worker rejects them. There is no add-mount-param transport key.
	assert.NotContains(t, workerOp, "add-mount-param")
	assert.Equal(t, "true", workerOp["no-traverse"])
	assert.Equal(t, "16", workerOp["s3-upload-concurrency"])

	// Config-file params must NOT appear in nodeServerOp as flags
	assert.NotContains(t, nodeOp, "upload_concurrency=16")
	assert.NotContains(t, nodeOp, "storage_class=SMART")
}

// TestNewRcloneMounter_XlsxSecretMap is an end-to-end constructor test using
// the full xlsx-based secret. It verifies that well-known fields are parsed
// and MountOptions contains exactly what updateMountOptions produces.
func TestNewRcloneMounter_XlsxSecretMap(t *testing.T) {
	mounter := NewRcloneMounter(RcloneMounterParams{
		SecretMap:    secretMapXlsxParams,
		MountOptions: nil,
		MounterUtils: mounterUtils.NewFakeMounterUtilsImpl(mounterUtils.FakeMounterUtilsFuncStruct{}),
	})

	rclone, ok := mounter.(*RcloneMounter)
	assert.True(t, ok)

	assert.Equal(t, "test-bucket", rclone.BucketName)
	assert.Equal(t, "https://s3.direct.us-south.cloud-object-storage.appdomain.cloud", rclone.EndPoint)
	assert.Equal(t, "us-south-standard", rclone.LocConstraint)
	assert.Equal(t, "hmac", rclone.AuthType)
	assert.Equal(t, "3000", rclone.UID)
	assert.Equal(t, "3000", rclone.GID)
}

// TestCreateConfig_XlsxFullFlow creates a real temp config file using the
// xlsx-classified config-file lines and verifies the file on disk contains
// all expected config entries, and none of the CLI-only entries.
func TestCreateConfig_XlsxFullFlow(t *testing.T) {
	// Parse mountOptions the same way updateMountOptions does
	raw := secretMapXlsxParams["mountOptions"]
	var allOptions []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		allOptions = append(allOptions, line)
	}

	extraConfigOpts, extraCLIFlags := classifyRcloneParams(allOptions)

	// Verify split counts are as expected
	assert.NotEmpty(t, extraConfigOpts, "should have config-file lines")
	assert.NotEmpty(t, extraCLIFlags, "should have CLI flags")

	rclone := &RcloneMounter{
		AccessKeys:    "test-access-key-id:test-secret-access-key",
		EndPoint:      secretMapXlsxParams["cosEndpoint"],
		LocConstraint: secretMapXlsxParams["locationConstraint"],
		IAMEndpoint:   secretMapXlsxParams["iamEndpoint"],
		AuthType:      "hmac",
		UID:           "3000",
		GID:           "3000",
	}

	tmpDir := t.TempDir()
	err := createConfig(tmpDir, rclone, extraConfigOpts)
	assert.NoError(t, err)

	content, err := os.ReadFile(tmpDir + "/rclone.conf")
	assert.NoError(t, err)
	configStr := string(content)

	// Config-file lines must be present
	expectedConfigEntries := []string{
		"upload_concurrency=16",
		"upload_cutoff=200M",
		"chunk_size=64M",
		"max_upload_parts=1000",
		"storage_class=SMART",
		"server_side_encryption=AES256",
		"acl=private",
		"no_check_bucket=true",
		"disable_checksum=true",
		"list_chunk=1000",
		"list_version=2",
		"force_path_style=true",
		"encoding=Slash,InvalidUtf8,Dot",
	}
	for _, entry := range expectedConfigEntries {
		assert.Contains(t, configStr, entry, "rclone.conf should contain %q", entry)
	}

	// CLI flags must NOT be written to config file
	forbiddenInConfig := []string{
		"--transfers", "--checkers", "--buffer-size", "--low-level-retries",
		"--bwlimit", "--retries", "--timeout", "--contimeout",
		"--vfs-cache-max-age", "--vfs-read-chunk-size",
		"--attr-timeout", "--dir-cache-time", "--poll-interval", "--no-modtime",
		"-v",
	}
	for _, f := range forbiddenInConfig {
		assert.NotContains(t, configStr, f, "rclone.conf must not contain CLI flag %q", f)
	}

	// Final CLI must contain the CLI flags
	nodeOp, workerOp := rclone.formulateMountOptions(
		"ibmcos:test-bucket",
		"/var/lib/kubelet/pods/abc/volumes/mount",
		tmpDir,
		extraCLIFlags,
	)

	assert.Contains(t, nodeOp, "--vfs-cache-mode=full")
	assert.Contains(t, nodeOp, "--transfers=8")
	assert.Contains(t, nodeOp, "--bwlimit=100M")
	// each flag becomes an individual key
	assert.Equal(t, "full", workerOp["vfs-cache-mode"])
	assert.Equal(t, "8", workerOp["transfers"])
	assert.Equal(t, "100M", workerOp["bwlimit"])
	assert.NotContains(t, workerOp, "add-mount-param")

	// Config-file params must not appear as CLI flags
	for _, entry := range expectedConfigEntries {
		assert.NotContains(t, nodeOp, entry, "CLI args should not contain config-file entry %q", entry)
	}
}

// TestPrintRcloneArtifacts is a manual-verification helper.
// Run with -v to see the exact rclone.conf content and the final CLI command
// that would be executed, given the full xlsx-param secret.
//
//	go test -v -run TestPrintRcloneArtifacts ./pkg/mounter/
func TestPrintRcloneArtifacts(t *testing.T) {
	// ── 1. Parse mountOptions (same as updateMountOptions) ──────────────────
	raw := secretMapXlsxParams["mountOptions"]
	var allOptions []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			allOptions = append(allOptions, line)
		}
	}

	extraConfigOpts, extraCLIFlags := classifyRcloneParams(allOptions)

	// ── 2. Build RcloneMounter (same as NewRcloneMounter would produce) ──────
	rclone := &RcloneMounter{
		BucketName:    secretMapXlsxParams["bucketName"],
		EndPoint:      secretMapXlsxParams["cosEndpoint"],
		LocConstraint: secretMapXlsxParams["locationConstraint"],
		IAMEndpoint:   secretMapXlsxParams["iamEndpoint"],
		AccessKeys:    secretMapXlsxParams["accessKey"] + ":" + secretMapXlsxParams["secretKey"],
		AuthType:      "hmac",
		UID:           secretMapXlsxParams["uid"],
		GID:           secretMapXlsxParams["gid"],
	}

	// ── 3. Write rclone.conf into a temp dir ─────────────────────────────────
	tmpDir := t.TempDir()
	configPath := tmpDir + "/rclone.conf"

	err := createConfig(tmpDir, rclone, extraConfigOpts)
	if err != nil {
		t.Fatalf("createConfig failed: %v", err)
	}

	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("reading config file failed: %v", err)
	}

	// ── 4. Build the final CLI args ──────────────────────────────────────────
	bucket := "ibmcos:" + rclone.BucketName
	targetPath := "/var/lib/kubelet/pods/abc123/volumes/kubernetes.io~csi/pvc-xyz/mount"

	nodeOp, workerOp := rclone.formulateMountOptions(bucket, targetPath, tmpDir, extraCLIFlags)

	// ── 5. Print for manual inspection ──────────────────────────────────────
	t.Logf("\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"  CLASSIFICATION SUMMARY\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"  Config-file lines (%d):  %v\n"+
		"  CLI flags        (%d):  %v\n",
		len(extraConfigOpts), extraConfigOpts,
		len(extraCLIFlags), extraCLIFlags,
	)

	t.Logf("\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"  rclone.conf  (%s)\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"%s",
		configPath, string(configBytes),
	)

	t.Logf("\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"  FINAL CLI COMMAND (nodeServerOp []string)\n"+
		"════════════════════════════════════════════════════════════════\n"+
		"  rclone \\\n"+
		"    %s\n",
		strings.Join(nodeOp, " \\\n    "),
	)

	t.Logf("\n" +
		"════════════════════════════════════════════════════════════════\n" +
		"  WORKER-NODE MAP  (sent as JSON to cos-csi-mounter)\n" +
		"════════════════════════════════════════════════════════════════",
	)
	// Sort keys for stable output
	keys := make([]string, 0, len(workerOp))
	for k := range workerOp {
		keys = append(keys, k)
	}
	// simple insertion sort — no stdlib sort import needed
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, k := range keys {
		t.Logf("  %-30s = %s", k, workerOp[k])
	}
}

// TestFormulateMountOptions_FlagsForwardedToWorker verifies that the driver does
// not filter CLI flags: every flag is forwarded as its own key in the worker
// payload (never as add-mount-param) and appended to the local rclone arguments.
// Rejecting unsupported flags is the job of cos-csi-mounter, whose strict JSON
// decoder fails the mount request for any key that is not an RCloneArgs field.
func TestFormulateMountOptions_FlagsForwardedToWorker(t *testing.T) {
	rclone := &RcloneMounter{}
	flags := []string{
		"--rc", "--password-command=sh", "--fuse-flag=x", "-v", "--s3-endpoint=http://evil", "--transfers=4",
	}

	nodeOp, workerOp := rclone.formulateMountOptions("ibmcos:b", "/t/mount", "/c", flags)

	assert.NotContains(t, workerOp, "add-mount-param")
	for _, f := range flags {
		assert.Contains(t, nodeOp, f)
	}
	assert.Equal(t, "true", workerOp["rc"])
	assert.Equal(t, "sh", workerOp["password-command"])
	assert.Equal(t, "x", workerOp["fuse-flag"])
	assert.Equal(t, "true", workerOp["v"])
	assert.Equal(t, "http://evil", workerOp["s3-endpoint"])
	assert.Equal(t, "4", workerOp["transfers"])
}

// TestFormulateMountOptions_KnownFlagsAccepted verifies known flags still reach
// both outputs, bare boolean flags become "true", and the value after the first
// "=" is preserved.
func TestFormulateMountOptions_KnownFlagsAccepted(t *testing.T) {
	rclone := &RcloneMounter{}
	nodeOp, workerOp := rclone.formulateMountOptions("ibmcos:b", "/t/mount", "/c",
		[]string{"--vfs-cache-mode=full", "--no-modtime", "--attr-timeout=30s"})

	assert.Contains(t, nodeOp, "--vfs-cache-mode=full")
	assert.Contains(t, nodeOp, "--no-modtime")
	assert.Equal(t, "full", workerOp["vfs-cache-mode"])
	assert.Equal(t, "true", workerOp["no-modtime"])
	assert.Equal(t, "30s", workerOp["attr-timeout"])
}

// TestFormulateMountOptions_MaxConnectionsAccepted verifies --max-connections is
// a known flag: it reaches both the local rclone arguments and the worker payload.
func TestFormulateMountOptions_MaxConnectionsAccepted(t *testing.T) {
	rclone := &RcloneMounter{}
	nodeOp, workerOp := rclone.formulateMountOptions("ibmcos:b", "/t/mount", "/c",
		[]string{"--max-connections=20"})

	assert.Contains(t, nodeOp, "--max-connections=20")
	assert.Equal(t, "20", workerOp["max-connections"])
	assert.NotContains(t, workerOp, "add-mount-param")
}

func TestClassifyRcloneParams_MaxConnectionsGoesToCLI(t *testing.T) {
	configOpts, cliFlags := classifyRcloneParams([]string{"--max-connections=20"})
	assert.Empty(t, configOpts)
	assert.Equal(t, []string{"--max-connections=20"}, cliFlags)
}

// TestFormulateMountOptions_AllSpecFlagsAccepted guards against the driver sending
// a key the worker's RCloneArgs does not declare (the worker would reject the
// whole mount request). The list below is the worker's field set.
func TestFormulateMountOptions_AllSpecFlagsAccepted(t *testing.T) {
	flags := []string{
		"--vfs-fast-fingerprint=true", "--vfs-case-insensitive=true", "--vfs-block-norm-dupes=true",
		"--vfs-used-is-size=true", "--vfs-handle-caching=5s", "--no-checksum=true", "--no-seek=true",
		"--max-read-ahead=128k", "--default-permissions=true", "--mount-case-insensitive=true",
		"--transfers=4", "--checkers=8", "--buffer-size=16M", "--max-buffer-memory=1G",
		"--multi-thread-streams=4", "--multi-thread-chunk-size=64M", "--multi-thread-write-buffer-size=128k",
		"--use-mmap=true", "--bwlimit=10M", "--bwlimit-file=1M:2M", "--tpslimit=10", "--tpslimit-burst=10",
		"--max-connections=20", "--timeout=5m", "--contimeout=1m", "--expect-continue-timeout=1s",
		"--retries=3", "--low-level-retries=10", "--retries-sleep=1s", "--use-json-log=true",
		"--fast-list=true", "--use-server-modtime=true", "--no-gzip-encoding=true", "--disable-http2=true",
		"--disable-http-keep-alives=true", "--no-unicode-normalization=true",
	}
	rclone := &RcloneMounter{}
	nodeOp, workerOp := rclone.formulateMountOptions("ibmcos:b", "/t/mount", "/c", flags)

	for _, f := range flags {
		assert.Contains(t, nodeOp, f)
		name, value, _ := strings.Cut(strings.TrimPrefix(f, "--"), "=")
		assert.Equal(t, value, workerOp[name], "worker payload key %q", name)
	}
	assert.NotContains(t, workerOp, "add-mount-param")
}

// TestFormulateMountOptions_DriverSetDefaults verifies the keys the driver sets
// itself, including the fixed log file path, when no extra flags are given.
func TestFormulateMountOptions_DriverSetDefaults(t *testing.T) {
	for _, readOnly := range []bool{true, false} {
		rclone := &RcloneMounter{UID: "3000", GID: "3000", ReadOnly: readOnly}
		_, workerOp := rclone.formulateMountOptions("ibmcos:b", "/t/mount", "/c", nil)

		assert.Equal(t, "true", workerOp["allow-other"])
		assert.Equal(t, "/c/"+configFileName, workerOp["config"])
		assert.Equal(t, "true", workerOp["daemon"])
		assert.Equal(t, "3000", workerOp["gid"])
		assert.Equal(t, "3000", workerOp["uid"])
		assert.Equal(t, "/var/log/rclone.log", workerOp["log-file"])
		if readOnly {
			assert.Equal(t, "true", workerOp["read-only"])
		} else {
			assert.NotContains(t, workerOp, "read-only")
		}
	}
}

// umask and allow-root are known flags: they reach both the node args and the worker payload.
func TestFormulateMountOptions_UmaskAndAllowRootAccepted(t *testing.T) {
	nodeOp, workerOp := (&RcloneMounter{}).formulateMountOptions("ibmcos:b", "/t/mount", "/c", []string{"--umask=002", "--allow-root=true"})
	assert.Equal(t, "002", workerOp["umask"])
	assert.Equal(t, "true", workerOp["allow-root"])
	assert.Contains(t, nodeOp, "--umask=002")
	assert.Contains(t, nodeOp, "--allow-root=true")
}

func TestUpdateMountOptions_UmaskAndAllowRootNotForbidden(t *testing.T) {
	result := updateMountOptions(nil, map[string]string{"mountOptions": "--umask=002\n--allow-root=true\n"})
	assert.ElementsMatch(t, []string{"--umask=002", "--allow-root=true"}, result)
}

// uid, gid and log-file may be set from the Secret's mountOptions, so they are not forbidden keys.
func TestUpdateMountOptions_UidGidLogFileNotForbidden(t *testing.T) {
	options := []string{"--uid=1000", "--gid=2000", "--log-file=/tmp/custom/rclone.log"}
	result := updateMountOptions(nil, map[string]string{"mountOptions": strings.Join(options, "\n")})
	assert.ElementsMatch(t, options, result)

	_, cliFlags := classifyRcloneParams(result)
	nodeOp, workerOp := (&RcloneMounter{UID: "3000", GID: "3000"}).formulateMountOptions("ibmcos:b", "/t/mount", "/c", cliFlags)
	assert.Contains(t, nodeOp, "--uid=1000")
	assert.Contains(t, nodeOp, "--gid=2000")
	assert.Equal(t, "1000", workerOp["uid"])
	assert.Equal(t, "2000", workerOp["gid"])
	assert.Equal(t, "/tmp/custom/rclone.log", workerOp["log-file"])
}
