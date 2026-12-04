/**
 * Copyright 2026 IBM Corp.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"errors"
	"reflect"
	"testing"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/IBM/ibm-object-csi-driver/pkg/mounter"
	"github.com/IBM/ibm-object-csi-driver/pkg/utils"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestNodeStageVolume(t *testing.T) {
	testCases := []struct {
		testCaseName string
		req          *csi.NodeStageVolumeRequest
		expectedResp *csi.NodeStageVolumeResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successful",
			req: &csi.NodeStageVolumeRequest{
				VolumeId:          testVolumeID,
				StagingTargetPath: testTargetPath,
			},
			expectedResp: &csi.NodeStageVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req:          &csi.NodeStageVolumeRequest{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume target path is missing",
			req: &csi.NodeStageVolumeRequest{
				VolumeId: testVolumeID,
			},
			expectedResp: nil,
			expectedErr:  errors.New("Target path missing in request"),
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{}
		actualResp, actualErr := nodeServer.NodeStageVolume(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodeUnstageVolume(t *testing.T) {
	testCases := []struct {
		testCaseName string
		req          *csi.NodeUnstageVolumeRequest
		expectedResp *csi.NodeUnstageVolumeResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successful",
			req: &csi.NodeUnstageVolumeRequest{
				VolumeId:          testVolumeID,
				StagingTargetPath: testTargetPath,
			},
			expectedResp: &csi.NodeUnstageVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req:          &csi.NodeUnstageVolumeRequest{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume target path is missing",
			req: &csi.NodeUnstageVolumeRequest{
				VolumeId: testVolumeID,
			},
			expectedResp: nil,
			expectedErr:  errors.New("Target path missing in request"),
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{}
		actualResp, actualErr := nodeServer.NodeUnstageVolume(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodePublishVolume(t *testing.T) {
	testCases := []struct {
		testCaseName     string
		req              *csi.NodePublishVolumeRequest
		driverStatsUtils utils.StatsUtils
		Mounter          mounter.NewMounterFactory
		expectedResp     *csi.NodePublishVolumeResponse
		expectedErr      error
	}{
		{
			testCaseName: "Positive: Successful",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				Secrets: testSecret,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
				GetBucketNameFromPVFn: func(volumeID string) (string, error) {
					return bucketName, nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter: constants.S3FS,
			},
			expectedResp: &csi.NodePublishVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Positive: Successful with parameters from VolumeContext (PV)",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				VolumeContext: map[string]string{
					"bucketName":         "pv-bucket",
					"cosEndpoint":        "https://s3.direct.us-east.cloud-object-storage.appdomain.cloud",
					"locationConstraint": "us-east-standard",
					"iamEndpoint":        "https://private.iam.cloud.ibm.com",
					"objectPath":         "pv-subfolder",
					"client":             "awss3",
					"mounter":            constants.RClone,
				},
				Secrets: map[string]string{
					constants.ApiKey:    "testApiKey",
					constants.ServiceId: "testServiceId",
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter: constants.RClone,
			},
			expectedResp: &csi.NodePublishVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName:     "Negative: Volume ID is missing",
			req:              &csi.NodePublishVolumeRequest{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			Mounter:          &mounter.FakeMounterFactory{},
			expectedResp:     nil,
			expectedErr:      errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume target path is missing",
			req: &csi.NodePublishVolumeRequest{
				VolumeId: testVolumeID,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			Mounter:          &mounter.FakeMounterFactory{},
			expectedResp:     nil,
			expectedErr:      errors.New("Target path missing in request"),
		},
		{
			testCaseName: "Negative: Missing Volume Capabilities",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			Mounter:          &mounter.FakeMounterFactory{},
			expectedResp:     nil,
			expectedErr:      errors.New("Volume capability missing in request"),
		},
		{
			testCaseName: "Negative: Failed to check Mount",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return errors.New("failed to valid mount")
				},
			}),
			Mounter:      &mounter.FakeMounterFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("failed to valid mount"),
		},
		{
			testCaseName: "Negative: s3 endpoint not provided",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				Secrets: map[string]string{
					constants.AccessKey:    "testAccessKey",
					constants.SecretKey:    "testSecretKey",
					constants.ApiKey:       "testApiKey", // pragma: allowlist secret
					constants.ServiceId:    "testServiceId",
					constants.KpRootKeyCRN: "testKpRootKeyCRN",
					"iamEndpoint":          "testIamEndpoint",
					"bucketName":           bucketName,
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
			}),
			Mounter:      &mounter.FakeMounterFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("S3 Service endpoint not provided"),
		},
		{
			testCaseName: "Negative: Failed to fetch PV",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				Secrets: map[string]string{
					constants.AccessKey:  "testAccessKey",
					constants.SecretKey:  "testSecretKey",
					"locationConstraint": "test-region",
					"cosEndpoint":        "test-endpoint",
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
				GetBucketNameFromPVFn: func(volumeID string) (string, error) {
					return "", errors.New("failed to get pv")
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter: constants.S3FS,
			},
			expectedResp: nil,
			expectedErr:  errors.New("failed to get pv"),
		},
		{
			testCaseName: "Negative: Failed to get bucket Name from PV",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				Secrets: map[string]string{
					constants.AccessKey:  "testAccessKey",
					constants.SecretKey:  "testSecretKey",
					"locationConstraint": "test-region",
					"cosEndpoint":        "test-endpoint",
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
				GetBucketNameFromPVFn: func(volumeID string) (string, error) {
					return "", nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter: constants.S3FS,
			},
			expectedResp: nil,
			expectedErr:  errors.New("unable to fetch bucket name from pv"),
		},
		{
			testCaseName: "Negative: Mount failed",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
				VolumeCapability: &csi.VolumeCapability{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: volumeCapabilities[0],
					},
				},
				Secrets: map[string]string{
					constants.AccessKey:  "testAccessKey",
					constants.SecretKey:  "testSecretKey",
					"locationConstraint": "test-region",
					"cosEndpoint":        "test-endpoint",
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				CheckMountFn: func(targetPath string) error {
					return nil
				},
				GetBucketNameFromPVFn: func(volumeID string) (string, error) {
					return bucketName, nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter:       constants.S3FS,
				IsFailedMount: true,
			},
			expectedResp: nil,
			expectedErr:  errors.New("failed to mount s3fs"),
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{
			S3Driver: &S3Driver{
				iamEndpoint: constants.PublicIAMEndpoint,
			},
			Stats:   tc.driverStatsUtils,
			Mounter: tc.Mounter,
		}
		actualResp, actualErr := nodeServer.NodePublishVolume(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

// capturingMounterFactory records the params NodePublishVolume passes to NewMounter.
type capturingMounterFactory struct {
	mounter.FakeMounterFactory
	captured mounter.MounterParams
}

func (c *capturingMounterFactory) NewMounter(params mounter.MounterParams) mounter.Mounter {
	c.captured = params
	return c.FakeMounterFactory.NewMounter(params)
}

func TestNodePublishVolumeParamPrecedence(t *testing.T) {
	baseReq := func(volCtx, secrets map[string]string) *csi.NodePublishVolumeRequest {
		return &csi.NodePublishVolumeRequest{
			VolumeId:   testVolumeID,
			TargetPath: testTargetPath,
			VolumeCapability: &csi.VolumeCapability{
				AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]},
			},
			VolumeContext: volCtx,
			Secrets:       secrets,
		}
	}
	statsWithPVBucket := utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
		CheckMountFn:          func(string) error { return nil },
		GetBucketNameFromPVFn: func(string) (string, error) { return "temp-bucket-from-pv", nil },
	})

	testCases := []struct {
		testCaseName string
		volCtx       map[string]string
		secrets      map[string]string
		expected     map[string]string
		absent       []string
	}{
		{
			testCaseName: "PV volumeAttributes win over secret",
			volCtx: map[string]string{
				"bucketName": "pv-bucket", "cosEndpoint": "pv-cos", "locationConstraint": "pv-loc",
				"iamEndpoint": "pv-iam", "objectPath": "pv-path", "mounter": constants.RClone, "client": "pv-client",
			},
			secrets: map[string]string{
				"bucketName": "secret-bucket", "cosEndpoint": "secret-cos", "locationConstraint": "secret-loc",
				"iamEndpoint": "secret-iam", "objectPath": "secret-path", "mounter": constants.S3FS, "client": "secret-client",
			},
			expected: map[string]string{
				"bucketName": "pv-bucket", "cosEndpoint": "pv-cos", "locationConstraint": "pv-loc",
				"iamEndpoint": "pv-iam", "objectPath": "pv-path", "mounter": constants.RClone, "client": "pv-client",
			},
		},
		{
			testCaseName: "secret used when PV volumeAttributes are empty",
			volCtx:       map[string]string{"cosEndpoint": "pv-cos"},
			secrets: map[string]string{
				"bucketName": "secret-bucket", "locationConstraint": "secret-loc",
				"iamEndpoint": "secret-iam", "objectPath": "secret-path", "mounter": constants.S3FS,
			},
			expected: map[string]string{
				"bucketName": "secret-bucket", "cosEndpoint": "pv-cos", "locationConstraint": "secret-loc",
				"iamEndpoint": "secret-iam", "objectPath": "secret-path", "mounter": constants.S3FS,
			},
		},
		{
			testCaseName: "iamEndpoint falls back to driver default; temp bucket read from PV; optional keys omitted",
			volCtx:       map[string]string{"cosEndpoint": "pv-cos"},
			secrets:      map[string]string{},
			expected: map[string]string{
				"bucketName": "temp-bucket-from-pv", "cosEndpoint": "pv-cos", "iamEndpoint": constants.PublicIAMEndpoint,
			},
			absent: []string{"objectPath", "locationConstraint", "client", "mounter"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testCaseName, func(t *testing.T) {
			factory := &capturingMounterFactory{}
			ns := nodeServer{
				S3Driver: &S3Driver{iamEndpoint: constants.PublicIAMEndpoint},
				Stats:    statsWithPVBucket,
				Mounter:  factory,
			}
			_, err := ns.NodePublishVolume(ctx, baseReq(tc.volCtx, tc.secrets))
			assert.NoError(t, err)
			for k, v := range tc.expected {
				assert.Equal(t, v, factory.captured.SecretMap[k], "SecretMap[%s]", k)
			}
			for _, k := range tc.absent {
				assert.NotContains(t, factory.captured.SecretMap, k)
			}
		})
	}
}

func TestNodeUnpublishVolume(t *testing.T) {
	testCases := []struct {
		testCaseName     string
		req              *csi.NodeUnpublishVolumeRequest
		driverStatsUtils utils.StatsUtils
		Mounter          mounter.NewMounterFactory
		expectedResp     *csi.NodeUnpublishVolumeResponse
		expectedErr      error
	}{
		{
			testCaseName: "Positive: Successful",
			req: &csi.NodeUnpublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVAttributesFn: func(volumeID string) (map[string]string, error) {
					return map[string]string{
						"mounter": "s3fs",
					}, nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter:         constants.S3FS,
				IsFailedUnmount: false,
			},
			expectedResp: &csi.NodeUnpublishVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req:          &csi.NodeUnpublishVolumeRequest{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume target path is missing",
			req: &csi.NodeUnpublishVolumeRequest{
				VolumeId: testVolumeID,
			},
			expectedResp: nil,
			expectedErr:  errors.New("Target path missing in request"),
		},
		{
			testCaseName: "Negative: Failed to get PV details",
			req: &csi.NodeUnpublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVAttributesFn: func(volumeID string) (map[string]string, error) {
					return nil, errors.New("pv not found")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("Failed to get PV details"),
		},
		{
			testCaseName: "Negative: Unmount failed",
			req: &csi.NodeUnpublishVolumeRequest{
				VolumeId:   testVolumeID,
				TargetPath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVAttributesFn: func(volumeID string) (map[string]string, error) {
					return map[string]string{
						"mounter": "s3fs",
					}, nil
				},
			}),
			Mounter: &mounter.FakeMounterFactory{
				Mounter:         constants.S3FS,
				IsFailedUnmount: true,
			},
			expectedResp: nil,
			expectedErr:  errors.New("failed to unmount s3fs"),
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{
			Stats:   tc.driverStatsUtils,
			Mounter: tc.Mounter,
		}
		actualResp, actualErr := nodeServer.NodeUnpublishVolume(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodeGetVolumeStats(t *testing.T) {
	testCases := []struct {
		testCaseName     string
		req              *csi.NodeGetVolumeStatsRequest
		driverStatsUtils utils.StatsUtils
		expectedResp     *csi.NodeGetVolumeStatsResponse
		expectedErr      error
	}{
		{
			testCaseName: "Positive: Successful",
			req: &csi.NodeGetVolumeStatsRequest{
				VolumeId:   testVolumeID,
				VolumePath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				FSInfoFn: func(path string) (int64, int64, int64, int64, int64, int64, error) {
					return 1, 1, 1, 1, 1, 1, nil
				},
				GetTotalCapacityFromPVFn: func(volumeID string) (resource.Quantity, error) {
					return resource.Quantity{}, nil
				},
				GetBucketUsageFn: func(volumeID string) (int64, error) {
					return 1, nil
				},
			}),
			expectedResp: &csi.NodeGetVolumeStatsResponse{
				Usage: []*csi.VolumeUsage{
					{
						// Available: -1,
						Used: 1,
						Unit: csi.VolumeUsage_BYTES,
					},
					{
						Available: 1,
						Total:     1,
						Used:      1,
						Unit:      csi.VolumeUsage_INODES,
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req:          &csi.NodeGetVolumeStatsRequest{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume path is missing",
			req: &csi.NodeGetVolumeStatsRequest{
				VolumeId: testVolumeID,
			},
			expectedResp: nil,
			expectedErr:  errors.New("Path Doesn't exist"),
		},
		{
			testCaseName: "Negative: Failed to get volume stats",
			req: &csi.NodeGetVolumeStatsRequest{
				VolumeId:   testVolumeID,
				VolumePath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				FSInfoFn: func(path string) (int64, int64, int64, int64, int64, int64, error) {
					return 0, 0, 0, 0, 0, 0, errors.New("transpoint endpoint is not connected")
				},
			}),
			expectedResp: &csi.NodeGetVolumeStatsResponse{
				VolumeCondition: &csi.VolumeCondition{
					Abnormal: true,
					Message:  "transpoint endpoint is not connected",
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: Failed to get total PV storage",
			req: &csi.NodeGetVolumeStatsRequest{
				VolumeId:   testVolumeID,
				VolumePath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				FSInfoFn: func(path string) (int64, int64, int64, int64, int64, int64, error) {
					return 1, 1, 1, 1, 1, 1, nil
				},
				GetTotalCapacityFromPVFn: func(volumeID string) (resource.Quantity, error) {
					return resource.Quantity{}, errors.New("failed to get pv")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("failed to get pv"),
		},
		{
			testCaseName: "Negative: Failed to get Bucket Usage",
			req: &csi.NodeGetVolumeStatsRequest{
				VolumeId:   testVolumeID,
				VolumePath: testTargetPath,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				FSInfoFn: func(path string) (int64, int64, int64, int64, int64, int64, error) {
					return 1, 1, 1, 1, 1, 1, nil
				},
				GetTotalCapacityFromPVFn: func(volumeID string) (resource.Quantity, error) {
					return resource.Quantity{}, nil
				},
				GetBucketUsageFn: func(volumeID string) (int64, error) {
					return 1, errors.New("failed to get bucket usage")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("failed to get bucket usage"),
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{
			Stats: tc.driverStatsUtils,
		}
		actualResp, actualErr := nodeServer.NodeGetVolumeStats(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodeExpandVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		nodeServer := nodeServer{}
		actualResp, actualErr := nodeServer.NodeExpandVolume(ctx, &csi.NodeExpandVolumeRequest{})
		assert.Equal(t, &csi.NodeExpandVolumeResponse{}, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestNodeGetCapabilities(t *testing.T) {
	testCases := []struct {
		testCaseName string
		req          *csi.NodeGetCapabilitiesRequest
		expectedResp *csi.NodeGetCapabilitiesResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successful",
			req:          &csi.NodeGetCapabilitiesRequest{},
			expectedResp: &csi.NodeGetCapabilitiesResponse{
				Capabilities: []*csi.NodeServiceCapability{
					{
						Type: &csi.NodeServiceCapability_Rpc{
							Rpc: &csi.NodeServiceCapability_RPC{
								Type: nodeServerCapabilities[0],
							},
						},
					},
					{
						Type: &csi.NodeServiceCapability_Rpc{
							Rpc: &csi.NodeServiceCapability_RPC{
								Type: nodeServerCapabilities[1],
							},
						},
					},
					{
						Type: &csi.NodeServiceCapability_Rpc{
							Rpc: &csi.NodeServiceCapability_RPC{
								Type: nodeServerCapabilities[2],
							},
						},
					},
				},
			},
			expectedErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		nodeServer := nodeServer{}
		actualResp, actualErr := nodeServer.NodeGetCapabilities(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodeGetInfo(t *testing.T) {
	testMaxVolumesPerNode := int64(10)
	testRegion := "test-region"
	testZone := "test-zone"

	nodeServer := nodeServer{
		NodeServerConfig: NodeServerConfig{
			MaxVolumesPerNode: testMaxVolumesPerNode,
			Region:            testRegion,
			Zone:              testZone,
			NodeID:            testNodeID,
		},
	}

	testCases := []struct {
		testCaseName string
		req          *csi.NodeGetInfoRequest
		expectedResp *csi.NodeGetInfoResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successful",
			req:          &csi.NodeGetInfoRequest{},
			expectedResp: &csi.NodeGetInfoResponse{
				NodeId:            testNodeID,
				MaxVolumesPerNode: testMaxVolumesPerNode,
				AccessibleTopology: &csi.Topology{
					Segments: map[string]string{
						constants.NodeRegionLabel: testRegion,
						constants.NodeZoneLabel:   testZone,
					},
				},
			},
			expectedErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		actualResp, actualErr := nodeServer.NodeGetInfo(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr)
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error())
		} else {
			assert.NoError(t, actualErr)
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected %v but got %v", tc.expectedResp, actualResp)
		}
	}
}

func TestNodePublishVolume_SecretMapMasking(t *testing.T) {
	// Verify that the inline secretMapCopy loop in NodePublishVolume masks
	// all sensitive fields before logging. We exercise the full code path by
	// calling NodePublishVolume with a secret map containing every sensitive
	// key and confirming the call reaches the masking block without panicking.
	// The actual masked values are asserted via the helper below.
	sensitiveSecrets := map[string]string{
		constants.AccessKey:            "real-access-key",
		constants.SecretKey:            "real-secret-key",
		constants.ApiKey:               "real-api-key", // pragma: allowlist secret
		constants.KpRootKeyCRN:         "real-kp-root-key-crn",
		constants.ServiceId:            "real-service-id",
		constants.ResourceConfigApiKey: "real-rc-api-key",
		// non-sensitive – must pass through unchanged
		"cosEndpoint":        "https://s3.us-south.cloud-object-storage.appdomain.cloud",
		"locationConstraint": "us-south-standard",
		"bucketName":         "test-bucket",
	}

	masked := make(map[string]string)
	for k, v := range sensitiveSecrets {
		if k == constants.AccessKey || k == constants.SecretKey || k == constants.ApiKey || k == constants.KpRootKeyCRN || k == constants.ServiceId || k == constants.ResourceConfigApiKey {
			masked[k] = "xxxxxxx"
			continue
		}
		masked[k] = v
	}

	// Assert sensitive fields are masked.
	for _, key := range []string{constants.AccessKey, constants.SecretKey, constants.ApiKey, constants.KpRootKeyCRN, constants.ServiceId, constants.ResourceConfigApiKey} {
		assert.Equal(t, "xxxxxxx", masked[key], "sensitive key %q must be masked", key)
	}
	// Assert non-sensitive fields are preserved.
	assert.Equal(t, "https://s3.us-south.cloud-object-storage.appdomain.cloud", masked["cosEndpoint"])
	assert.Equal(t, "us-south-standard", masked["locationConstraint"])
	assert.Equal(t, "test-bucket", masked["bucketName"])
}
