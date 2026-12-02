package mounter

import (
	"encoding/json"
	"os"
	"path"
	"testing"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/stretchr/testify/assert"
)

// nodePublishParams mirrors the SecretMap NodePublishVolume hands to NewMounter
// when every value comes from the PV volumeAttributes.
func nodePublishParams(mounterType string) (attrib, params map[string]string) {
	attrib = map[string]string{
		"mounter":            mounterType,
		"bucketName":         "pv-bucket",
		"cosEndpoint":        "https://s3.direct.us-south.cloud-object-storage.appdomain.cloud",
		"locationConstraint": "us-south-standard",
		"iamEndpoint":        "https://private.iam.cloud.ibm.com",
		"objectPath":         "/sub/dir",
	}
	params = map[string]string{
		constants.ApiKey:     "test-api-key",
		constants.ServiceId:  "test-service-id",
		"mounter":            mounterType,
		"bucketName":         "pv-bucket",
		"cosEndpoint":        attrib["cosEndpoint"],
		"locationConstraint": attrib["locationConstraint"],
		"iamEndpoint":        attrib["iamEndpoint"],
		"objectPath":         attrib["objectPath"],
	}
	return attrib, params
}

// restoreMounterHooks resets the package-level hooks these tests override.
func restoreMounterHooks(t *testing.T) {
	t.Helper()
	w, req, pw, cc, md, st := mountWorker, mounterRequest, writePassWrap, createConfigWrap, MakeDir, Stat
	t.Cleanup(func() {
		mountWorker, mounterRequest, writePassWrap, createConfigWrap, MakeDir, Stat = w, req, pw, cc, md, st
	})
	// s3fs Mount stats/creates a per-target dir under the host config path; keep it off the real FS.
	MakeDir = func(string, os.FileMode) error { return nil }
	Stat = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
}

func captureWorkerMount(t *testing.T, m Mounter) map[string]interface{} {
	t.Helper()
	mountWorker = true
	var payload string
	mounterRequest = func(p, _ string) error { payload = p; return nil }
	assert.NoError(t, m.Mount("", "/var/lib/kubelet/pods/p1/volumes/kubernetes.io~csi/pv/mount"))
	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(payload), &parsed))
	return parsed
}

func TestFieldsEndToEnd_S3FS(t *testing.T) {
	restoreMounterHooks(t)
	writePassWrap = func(_, _ string) error { return nil }
	attrib, params := nodePublishParams(constants.S3FS)

	m := NewCSIMounterFactory().NewMounter(MounterParams{
		Attrib: attrib, SecretMap: params, KnownS3FSOptions: GetKnownS3FSOptions(),
		DefaultMOMap: map[string]string{},
	})
	s3, ok := m.(*S3fsMounter)
	assert.True(t, ok, "mounter=s3fs must yield *S3fsMounter")
	assert.Equal(t, "pv-bucket", s3.BucketName)
	assert.Equal(t, "/sub/dir", s3.ObjectPath)
	assert.Equal(t, attrib["cosEndpoint"], s3.EndPoint)
	assert.Equal(t, "us-south-standard", s3.LocConstraint)
	assert.Equal(t, "https://private.iam.cloud.ibm.com", s3.IAMEndpoint)
	assert.Equal(t, "iam", s3.AuthType)

	got := captureWorkerMount(t, m)
	assert.Equal(t, "pv-bucket:/sub/dir", got["bucket"])
	assert.Equal(t, constants.S3FS, got["mounter"])
	args := got["args"].(map[string]interface{})
	assert.Equal(t, attrib["cosEndpoint"], args["url"])
	assert.Equal(t, "us-south-standard", args["endpoint"])
	assert.Equal(t, "https://private.iam.cloud.ibm.com", args["ibm_iam_endpoint"])
	assert.Equal(t, "true", args["ibm_iam_auth"])
}

func TestFieldsEndToEnd_Rclone(t *testing.T) {
	restoreMounterHooks(t)
	attrib, params := nodePublishParams(constants.RClone)

	m := NewCSIMounterFactory().NewMounter(MounterParams{Attrib: attrib, SecretMap: params})
	rc, ok := m.(*RcloneMounter)
	assert.True(t, ok, "mounter=rclone must yield *RcloneMounter")
	assert.Equal(t, "pv-bucket", rc.BucketName)
	assert.Equal(t, "/sub/dir", rc.ObjectPath)
	assert.Equal(t, attrib["cosEndpoint"], rc.EndPoint)
	assert.Equal(t, "us-south-standard", rc.LocConstraint)
	assert.Equal(t, "https://private.iam.cloud.ibm.com", rc.IAMEndpoint)
	assert.Equal(t, "iam", rc.AuthType)
	assert.Equal(t, "test-service-id", rc.serviceInstanceID)

	// Real rclone.conf written to a temp dir
	confDir := t.TempDir()
	createConfigWrap = func(_ string, r *RcloneMounter, extra []string) error {
		return createConfig(confDir, r, extra)
	}
	got := captureWorkerMount(t, m)
	// leading "/" of objectPath is trimmed for rclone
	assert.Equal(t, "ibmcos:pv-bucket/sub/dir", got["bucket"])
	assert.Equal(t, constants.RClone, got["mounter"])

	conf, err := os.ReadFile(path.Join(confDir, configFileName))
	assert.NoError(t, err)
	for _, want := range []string{
		"endpoint = " + attrib["cosEndpoint"],
		"location_constraint = us-south-standard",
		"ibm_iam_endpoint = https://private.iam.cloud.ibm.com",
		"ibm_api_key = test-api-key",
		"ibm_resource_instance_id = test-service-id",
		"provider = IBMCOS",
	} {
		assert.Contains(t, string(conf), want)
	}
}

// With no objectPath the bucket string must be just the bucket (no stray ":" or "/").
func TestFieldsEndToEnd_NoObjectPath(t *testing.T) {
	restoreMounterHooks(t)
	writePassWrap = func(_, _ string) error { return nil }
	createConfigWrap = func(_ string, _ *RcloneMounter, _ []string) error { return nil }

	for mounterType, want := range map[string]string{constants.S3FS: "pv-bucket", constants.RClone: "ibmcos:pv-bucket"} {
		attrib, params := nodePublishParams(mounterType)
		delete(attrib, "objectPath")
		delete(params, "objectPath")
		m := NewCSIMounterFactory().NewMounter(MounterParams{
			Attrib: attrib, SecretMap: params, KnownS3FSOptions: GetKnownS3FSOptions(),
			DefaultMOMap: map[string]string{},
		})
		assert.Equal(t, want, captureWorkerMount(t, m)["bucket"], mounterType)
	}
}
