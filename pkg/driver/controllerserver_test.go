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
	"context"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/IBM/ibm-object-csi-driver/pkg/s3client"
	"github.com/IBM/ibm-object-csi-driver/pkg/utils"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	ctx = context.Background()

	driverName    = "testDriver"
	driverVersion = "testDriverVersion"

	testVolumeID   = "testVolumeID"
	testVolumeName = "test-volume-name"
	testTargetPath = "test/path"
	testNodeID     = "testNodeID"
	bucketName     = "testBucket"
	testPVCName    = "testPVCName"
	testPVCNs      = "testPVCNs"
	testSecretName = "testSecretName"
	testSecretNs   = "testSecretNs"

	testSecret = map[string]string{
		constants.AccessKey:    "testAccessKey",
		constants.SecretKey:    "testSecretKey",
		constants.ApiKey:       "testApiKey",
		constants.ServiceId:    "testServiceId",
		constants.KpRootKeyCRN: "testKpRootKeyCRN",
		"locationConstraint":   "test-region",
		"cosEndpoint":          "test-endpoint",
		"iamEndpoint":          "https://testIamEndpoint",
		"bucketName":           bucketName,
		"objectPath":           "test/object/path",
	}

	testEndpoint = flag.String("endpoint", "unix:/tmp/testcsi.sock", "Test CSI endpoint")
)

func TestCreateVolume(t *testing.T) {
	testCases := []struct {
		testCaseName     string
		req              *csi.CreateVolumeRequest
		cosSession       s3client.ObjectStorageSessionFactory
		driverStatsUtils utils.StatsUtils
		expectedResp     *csi.CreateVolumeResponse
		expectedErr      error
	}{
		{
			testCaseName: "Positive: Successfully created volume",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
				Secrets:    testSecret,
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId: testVolumeName,
					VolumeContext: map[string]string{
						"bucketName":         bucketName,
						"userProvidedBucket": "true",
						"locationConstraint": "test-region",
						"cosEndpoint":        "test-endpoint",
						"iamEndpoint":        "https://testIamEndpoint",
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Positive: kpRootKeyCRN is enabled while creating volume",
			req: &csi.CreateVolumeRequest{
				Name: strings.Repeat("vol", 22),
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
				Secrets: map[string]string{
					constants.AccessKey:        "testAccessKey",
					constants.SecretKey:        "testSecretKey",
					"locationConstraint":       "test-region",
					"cosEndpoint":              "test-endpoint",
					constants.KpRootKeyCRN:     "test-kpRootKeyCRN",
					constants.BucketVersioning: "true",
					"mounter":                  "s3fs",
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId: testVolumeName,
					VolumeContext: map[string]string{
						"userProvidedBucket": "false",
						"iamEndpoint":        constants.PublicIAMEndpoint,
						"locationConstraint": "test-region",
						"cosEndpoint":        "test-endpoint",
						"mounter":            "s3fs",
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Positive: Secret and PVC Names Different",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey:       testPVCName,
					constants.PVCNamespaceKey:  testPVCNs,
					constants.BucketVersioning: "true",
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return &v1.PersistentVolumeClaim{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{
								constants.SecretNameKey: testSecretName,
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return &v1.Secret{
						Data: func(m map[string]string) map[string][]byte {
							r := make(map[string][]byte)
							for k, v := range m {
								r[k] = []byte(v)
							}
							return r
						}(testSecret),
					}, nil
				},
			}),
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId: testVolumeName,
					VolumeContext: map[string]string{
						"bucketName":               bucketName,
						"userProvidedBucket":       "true",
						constants.PVCNameKey:       testPVCName,
						constants.PVCNamespaceKey:  testPVCNs,
						constants.BucketVersioning: "true",
						"locationConstraint":       "test-region",
						"cosEndpoint":              "test-endpoint",
						"iamEndpoint":              "https://testIamEndpoint",
						"objectPath":               "test/object/path",
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: Volume Name is missing",
			req: &csi.CreateVolumeRequest{
				Name: "",
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume name missing in request"),
		},
		{
			testCaseName: "Negative: Volume Capabilities are missing",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume Capabilities missing in request"),
		},
		{
			testCaseName: "Negative: Invalid Volume Capabilities",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessType: &csi.VolumeCapability_Block{
							Block: &csi.VolumeCapability_BlockVolume{},
						},
					},
				},
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("Volume type block Volume not supported"),
		},
		{
			testCaseName: "Negative: API Key is present in secret but not service ID",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Secrets: map[string]string{
					"iamEndpoint":        "testIAMEndpoint",
					constants.ApiKey:     "testAPIKey",
					"cosEndpoint":        "test-endpoint",
					"locationConstraint": "test-region",
				},
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("Error in getting credentials"),
		},
		{
			testCaseName: "Negative: cosEndpoint is missing",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Secrets: map[string]string{
					constants.AccessKey: "testAccessKey",
					constants.SecretKey: "testSecretKey",
				},
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("cosEndpoint unknown"),
		},
		{
			testCaseName: "Negative: locationConstraint is missing",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Secrets: map[string]string{
					constants.AccessKey: "testAccessKey",
					constants.SecretKey: "testSecretKey",
					"cosEndpoint":       "test-endpoint",
				},
			},
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("locationConstraint unknown"),
		},
		{
			testCaseName: "Negative: Failed to check bucket access",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
				Secrets:    testSecret,
			},
			cosSession: &s3client.FakeCOSSessionFactory{
				FailCheckBucketAccess: true,
			},
			expectedResp: nil,
			expectedErr:  errors.New("unable to access the bucket"),
		},
		{
			testCaseName: "Negative: Failed to create the bucket",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
				Secrets:    testSecret,
			},
			cosSession: &s3client.FakeCOSSessionFactory{
				FailCheckBucketAccess: true,
				FailCreateBucket:      true,
			},
			expectedResp: nil,
			expectedErr:  errors.New("unable to create the bucket"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, PVC Name not found",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      errors.New("pvcName not specified"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Failed to get PVC",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey: testPVCName,
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return nil, errors.New("failed to get pvc")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("PVC resource not found"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Secret Name not found",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey: testPVCName,
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return &v1.PersistentVolumeClaim{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{},
						},
					}, nil
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("could not fetch the secret"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Failed to get Secret",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey: testPVCName,
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return &v1.PersistentVolumeClaim{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{
								constants.SecretNameKey: testSecretName,
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return nil, errors.New("secrets \"test-cos-secret1\" not found")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("error getting Secret"),
		},
		{
			testCaseName: "Negative: Secret not found in PVC namespace",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey:      testPVCName,
					constants.PVCNamespaceKey: testPVCNs,
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return &v1.PersistentVolumeClaim{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{
								constants.SecretNameKey: testSecretName,
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return nil, errors.New("secrets \"testSecretName\" not found")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("error getting Secret"),
		},
		{
			testCaseName: "Negative: Invalid bucket versioning name in secret",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{},
				Secrets: map[string]string{
					constants.AccessKey:        "testAccessKey",
					constants.SecretKey:        "testSecretKey",
					"locationConstraint":       "test-region",
					"cosEndpoint":              "test-endpoint",
					constants.KpRootKeyCRN:     "test-kpRootKeyCRN",
					constants.BucketVersioning: "invalid-value",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      errors.New("Invalid BucketVersioning value in secret"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Invalid bucket versioning name in secret",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
				Parameters: map[string]string{
					constants.PVCNameKey:       testPVCName,
					constants.PVCNamespaceKey:  testPVCNs,
					constants.BucketVersioning: "invalid-value",
				},
			},
			cosSession: &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVCFn: func(pvcName, pvcNamespace string) (*v1.PersistentVolumeClaim, error) {
					return &v1.PersistentVolumeClaim{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{
								constants.SecretNameKey: testSecretName,
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return &v1.Secret{
						Data: func(m map[string]string) map[string][]byte {
							r := make(map[string][]byte)
							for k, v := range m {
								r[k] = []byte(v)
							}
							return r
						}(testSecret),
					}, nil
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("Invalid bucketVersioning value in storage class"),
		},
		{
			testCaseName: "Positive: quotaLimit=false (direct secrets)",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:     "testAccessKey",
					constants.SecretKey:     "testSecretKey",
					"locationConstraint":    "test-region",
					"cosEndpoint":           "test-endpoint",
					"bucketName":            bucketName,
					constants.QuotaLimitKey: "false",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId:      testVolumeName,
					CapacityBytes: 1073741824,
					VolumeContext: map[string]string{
						"bucketName":         bucketName,
						"userProvidedBucket": "true",
						"iamEndpoint":        constants.PublicIAMEndpoint,
						"locationConstraint": "test-region",
						"cosEndpoint":        "test-endpoint",
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: quotaLimit=true missing resourceConfigApiKey in direct secrets",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:     "testAccessKey",
					constants.SecretKey:     "testSecretKey",
					"locationConstraint":    "test-region",
					"cosEndpoint":           "test-endpoint",
					"bucketName":            bucketName,
					constants.QuotaLimitKey: "true",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr: status.Error(codes.InvalidArgument,
				"resourceConfigApiKey missing in secret, cannot set quota limit for bucket"),
		},

		{
			testCaseName: "Negative: quotaLimit has invalid value in direct secrets",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:     "testAccessKey",
					constants.SecretKey:     "testSecretKey",
					"locationConstraint":    "test-region",
					"cosEndpoint":           "test-endpoint",
					"bucketName":            bucketName,
					constants.QuotaLimitKey: "yes",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      status.Error(codes.InvalidArgument, `invalid quotaLimit value "yes": must be 'true' or 'false'`),
		},
		{
			testCaseName: "Negative: quotaLimit=true with zero capacity (direct secrets)",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 0},
				Secrets: map[string]string{
					constants.AccessKey:            "testAccessKey",
					constants.SecretKey:            "testSecretKey",
					"locationConstraint":           "test-region",
					"cosEndpoint":                  "test-endpoint",
					"bucketName":                   bucketName,
					constants.QuotaLimitKey:        "true",
					constants.ResourceConfigApiKey: "fake-res-conf-key",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      status.Error(codes.InvalidArgument, "enable quotaLimit requested but no positive storage size requested in PVC"),
		},
		{
			testCaseName: "Positive: quotaLimit=true with positive capacity (direct secrets)",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:            "testAccessKey",
					constants.SecretKey:            "testSecretKey",
					"locationConstraint":           "test-region",
					"cosEndpoint":                  "test-endpoint",
					"bucketName":                   bucketName,
					constants.QuotaLimitKey:        "true",
					constants.ResourceConfigApiKey: "fake-res-conf-key",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId:      testVolumeName,
					CapacityBytes: 1073741824,
					VolumeContext: map[string]string{
						"bucketName":         bucketName,
						"userProvidedBucket": "true",
						"iamEndpoint":        constants.PublicIAMEndpoint,
						"locationConstraint": "test-region",
						"cosEndpoint":        "test-endpoint",
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: quotaLimit=true UpdateQuotaLimit fails (direct secrets)",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:            "testAccessKey",
					constants.SecretKey:            "testSecretKey",
					"locationConstraint":           "test-region",
					"cosEndpoint":                  "test-endpoint",
					"bucketName":                   bucketName,
					constants.QuotaLimitKey:        "true",
					constants.ResourceConfigApiKey: "fake-res-conf-key",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{FailUpdateQuotaLimit: true},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      errors.New("failed to set bucket quota limit"),
		},
		{
			testCaseName: "Negative: quotaLimit=true UpdateQuotaLimit fails on temp bucket",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:            "testAccessKey",
					constants.SecretKey:            "testSecretKey",
					"locationConstraint":           "test-region",
					"cosEndpoint":                  "test-endpoint",
					"mounter":                      "s3fs",
					constants.QuotaLimitKey:        "true",
					constants.ResourceConfigApiKey: "fake-res-conf-key",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{FailUpdateQuotaLimit: true},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp:     nil,
			expectedErr:      errors.New("failed to set bucket quota limit"),
		},
		{
			testCaseName: "Positive: quotaLimit=true with positive capacity on temp bucket",
			req: &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 1073741824},
				Secrets: map[string]string{
					constants.AccessKey:            "testAccessKey",
					constants.SecretKey:            "testSecretKey",
					"locationConstraint":           "test-region",
					"cosEndpoint":                  "test-endpoint",
					"mounter":                      "s3fs",
					constants.QuotaLimitKey:        "true",
					constants.ResourceConfigApiKey: "fake-res-conf-key",
				},
			},
			cosSession:       &s3client.FakeCOSSessionFactory{},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			expectedResp: &csi.CreateVolumeResponse{
				Volume: &csi.Volume{
					VolumeId:      testVolumeName,
					CapacityBytes: 1073741824,
					VolumeContext: map[string]string{
						"bucketName":         "",
						"userProvidedBucket": "false",
						"iamEndpoint":        constants.PublicIAMEndpoint,
						"cosEndpoint":        "test-endpoint",
						"locationConstraint": "test-region",
						"mounter":            "s3fs",
					},
				},
			},
			expectedErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))
		controllerServer := &controllerServer{
			S3Driver: &S3Driver{
				iamEndpoint: constants.PublicIAMEndpoint,
			},
			cosSession: tc.cosSession,
			Stats:      tc.driverStatsUtils,
		}
		actualResp, actualErr := controllerServer.CreateVolume(ctx, tc.req)

		if tc.expectedErr != nil {
			assert.Error(t, actualErr, "expected error but got nil")
			assert.Contains(t, actualErr.Error(), tc.expectedErr.Error(), "error message mismatch")
		} else {
			assert.NoError(t, actualErr, "unexpected error")
		}

		if actualResp != nil {
			if actualResp.Volume != nil {
				if len(tc.req.Name) > 63 && tc.expectedResp != nil && tc.expectedResp.Volume != nil {
					tc.expectedResp.Volume.VolumeId = actualResp.Volume.VolumeId
				}

				if tc.expectedResp != nil && tc.expectedResp.Volume != nil &&
					actualResp.Volume.VolumeContext != nil {
					if bucketNameVal, ok := actualResp.Volume.VolumeContext["bucketName"]; ok {
						if strings.Contains(bucketNameVal, actualResp.Volume.VolumeId) {
							if tc.expectedResp.Volume.VolumeContext == nil {
								tc.expectedResp.Volume.VolumeContext = make(map[string]string)
							}
							tc.expectedResp.Volume.VolumeContext["bucketName"] = bucketNameVal
						}
					}
				}
			} else {
				t.Logf("Warning: Test %s - actualResp non-nil but Volume is nil - skipping adjustments", tc.testCaseName)
			}
		}

		if !reflect.DeepEqual(tc.expectedResp, actualResp) {
			t.Errorf("Expected response:\n%+v\nGot:\n%+v", tc.expectedResp, actualResp)
		}
	}
}

// credsCapturingSessionFactory records the credentials passed to NewObjectStorageSession.
type credsCapturingSessionFactory struct {
	s3client.FakeCOSSessionFactory
	creds *s3client.ObjectStorageCredentials
}

func (f *credsCapturingSessionFactory) NewObjectStorageSession(endpoint, region string, creds *s3client.ObjectStorageCredentials, lgr *zap.Logger) s3client.ObjectStorageSession {
	f.creds = creds
	return f.FakeCOSSessionFactory.NewObjectStorageSession(endpoint, region, creds, lgr)
}

func TestCreateVolumeIAMEndpointResolution(t *testing.T) {
	baseSecret := func(iam string) map[string]string {
		s := map[string]string{
			constants.AccessKey:  "testAccessKey",
			constants.SecretKey:  "testSecretKey",
			"cosEndpoint":        "test-endpoint",
			"locationConstraint": "test-region",
			"bucketName":         bucketName,
		}
		if iam != "" {
			s["iamEndpoint"] = iam
		}
		return s
	}
	testCases := []struct {
		testCaseName  string
		secretIAM     string
		paramIAM      string
		expectedIAM   string
		expectedInCtx string
	}{
		{"secret wins over storage class param", "https://secret-iam", "https://param-iam", "https://secret-iam", "https://secret-iam"},
		{"storage class param used when secret empty, and used for bucket ops", "", "https://param-iam", "https://param-iam", "https://param-iam"},
		{"driver env default used and stored in PV when none provided", "", "", constants.PublicIAMEndpoint, constants.PublicIAMEndpoint},
	}
	for _, tc := range testCases {
		t.Run(tc.testCaseName, func(t *testing.T) {
			factory := &credsCapturingSessionFactory{}
			cs := &controllerServer{
				S3Driver:   &S3Driver{iamEndpoint: constants.PublicIAMEndpoint},
				cosSession: factory,
				Stats:      utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			}
			params := map[string]string{}
			if tc.paramIAM != "" {
				params["iamEndpoint"] = tc.paramIAM
			}
			resp, err := cs.CreateVolume(ctx, &csi.CreateVolumeRequest{
				Name: testVolumeName,
				VolumeCapabilities: []*csi.VolumeCapability{
					{AccessMode: &csi.VolumeCapability_AccessMode{Mode: volumeCapabilities[0]}},
				},
				Parameters: params,
				Secrets:    baseSecret(tc.secretIAM),
			})
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedIAM, factory.creds.IAMEndpoint)
			assert.Equal(t, tc.expectedInCtx, resp.Volume.VolumeContext["iamEndpoint"])
		})
	}
}

func TestDeleteVolumeIAMEndpointResolution(t *testing.T) {
	testCases := []struct {
		testCaseName string
		pvIAM        string
		secretIAM    string
		directSecret map[string]string
		expectedIAM  string
	}{
		{
			testCaseName: "PV iamEndpoint wins over custom secret",
			pvIAM:        "https://pv-iam",
			secretIAM:    "https://secret-iam",
			expectedIAM:  "https://pv-iam",
		},
		{
			testCaseName: "custom secret iamEndpoint used when PV has none",
			pvIAM:        "",
			secretIAM:    "https://secret-iam",
			expectedIAM:  "https://secret-iam",
		},
		{
			testCaseName: "driver env default used when neither PV nor custom secret has iamEndpoint",
			pvIAM:        "",
			secretIAM:    "",
			expectedIAM:  constants.PublicIAMEndpoint,
		},
		{
			testCaseName: "direct secret iamEndpoint used when provided in request",
			directSecret: map[string]string{
				constants.AccessKey:  "testAccessKey",
				constants.SecretKey:  "testSecretKey",
				"cosEndpoint":        "pv-cos",
				"locationConstraint": "pv-loc",
				"iamEndpoint":        "https://direct-secret-iam",
			},
			expectedIAM: "https://direct-secret-iam",
		},
		{
			testCaseName: "driver env default used when direct secret has no iamEndpoint",
			directSecret: map[string]string{
				constants.AccessKey:  "testAccessKey",
				constants.SecretKey:  "testSecretKey",
				"cosEndpoint":        "pv-cos",
				"locationConstraint": "pv-loc",
			},
			expectedIAM: constants.PublicIAMEndpoint,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.testCaseName, func(t *testing.T) {
			factory := &credsCapturingSessionFactory{}
			cs := &controllerServer{
				S3Driver:   &S3Driver{iamEndpoint: constants.PublicIAMEndpoint},
				cosSession: factory,
				Stats: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
					GetPVFn: func(string) (*v1.PersistentVolume, error) {
						return &v1.PersistentVolume{Spec: v1.PersistentVolumeSpec{
							PersistentVolumeSource: v1.PersistentVolumeSource{CSI: &v1.CSIPersistentVolumeSource{
								NodePublishSecretRef: &v1.SecretReference{Name: testSecretName, Namespace: testSecretNs},
								VolumeAttributes: map[string]string{
									"cosEndpoint": "pv-cos", "locationConstraint": "pv-loc", "iamEndpoint": tc.pvIAM,
								},
							}},
						}}, nil
					},
					GetSecretFn: func(string, string) (*v1.Secret, error) {
						data := map[string][]byte{
							constants.AccessKey: []byte("testAccessKey"),
							constants.SecretKey: []byte("testSecretKey"),
						}
						if tc.secretIAM != "" {
							data["iamEndpoint"] = []byte(tc.secretIAM)
						}
						return &v1.Secret{Data: data}, nil
					},
					BucketToDeleteFn: func(string) (string, error) { return bucketName, nil },
				}),
			}
			req := &csi.DeleteVolumeRequest{VolumeId: testVolumeID, Secrets: tc.directSecret}
			_, err := cs.DeleteVolume(ctx, req)
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedIAM, factory.creds.IAMEndpoint)
		})
	}
}

func TestDeleteVolume(t *testing.T) {
	testCases := []struct {
		testCaseName     string
		req              *csi.DeleteVolumeRequest
		driverStatsUtils utils.StatsUtils
		cosSession       s3client.ObjectStorageSessionFactory
		expectedResp     *csi.DeleteVolumeResponse
		expectedErr      error
	}{
		{
			testCaseName: "Positive: Successfully deleted volume",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
				Secrets:  testSecret,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				BucketToDeleteFn: func(volumeID string) (string, error) {
					return bucketName, nil
				},
			}),
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: &csi.DeleteVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Positive: Successfully deleted volume: Secret and PVC Names Different",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVFn: func(volumeID string) (*v1.PersistentVolume, error) {
					return &v1.PersistentVolume{
						Spec: v1.PersistentVolumeSpec{
							PersistentVolumeSource: v1.PersistentVolumeSource{
								CSI: &v1.CSIPersistentVolumeSource{
									NodePublishSecretRef: &v1.SecretReference{
										Name:      testSecretName,
										Namespace: testSecretNs,
									},
								},
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return &v1.Secret{
						Data: func(m map[string]string) map[string][]byte {
							r := make(map[string][]byte)
							for k, v := range m {
								r[k] = []byte(v)
							}
							return r
						}(testSecret),
					}, nil
				},
				BucketToDeleteFn: func(volumeID string) (string, error) {
					return bucketName, nil
				},
			}),
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: &csi.DeleteVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req: &csi.DeleteVolumeRequest{
				VolumeId: "",
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			cosSession:       &s3client.FakeCOSSessionFactory{},
			expectedResp:     nil,
			expectedErr:      errors.New("Volume ID missing"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different: PV not found",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVFn: func(volumeID string) (*v1.PersistentVolume, error) {
					return nil, errors.New("pv not found")
				},
			}),
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: nil,
			expectedErr:  errors.New("pv not found"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Secret Name not found",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVFn: func(volumeID string) (*v1.PersistentVolume, error) {
					return &v1.PersistentVolume{
						Spec: v1.PersistentVolumeSpec{
							PersistentVolumeSource: v1.PersistentVolumeSource{
								CSI: &v1.CSIPersistentVolumeSource{
									NodePublishSecretRef: &v1.SecretReference{},
								},
							},
						},
					}, nil
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("Secret details not found"),
		},
		{
			testCaseName: "Negative: Secret and PVC Names Different, Secret not found",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				GetPVFn: func(volumeID string) (*v1.PersistentVolume, error) {
					return &v1.PersistentVolume{
						Spec: v1.PersistentVolumeSpec{
							ClaimRef: &v1.ObjectReference{
								Namespace: testPVCNs,
							},
							PersistentVolumeSource: v1.PersistentVolumeSource{
								CSI: &v1.CSIPersistentVolumeSource{
									NodePublishSecretRef: &v1.SecretReference{
										Name: testSecretName,
									},
								},
							},
						},
					}, nil
				},
				GetSecretFn: func(secretName, secretNamespace string) (*v1.Secret, error) {
					return nil, errors.New("secrets \"testSecretName\" not found")
				},
			}),
			expectedResp: nil,
			expectedErr:  errors.New("error getting Secret"),
		},
		{
			testCaseName: "Negative: Access Key not provided",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
				Secrets: map[string]string{
					"cosEndpoint":       "test-endpoint",
					constants.SecretKey: "testSecretKey",
				},
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{}),
			cosSession:       &s3client.FakeCOSSessionFactory{},
			expectedResp:     nil,
			expectedErr:      errors.New("Valid access credentials are not provided"),
		},
		{
			testCaseName: "Incomplete: Can't delete bucket",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
				Secrets:  testSecret,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				BucketToDeleteFn: func(volumeID string) (string, error) {
					return bucketName, nil
				},
			}),
			cosSession: &s3client.FakeCOSSessionFactory{
				FailDeleteBucket: true,
			},
			expectedResp: &csi.DeleteVolumeResponse{},
			expectedErr:  nil,
		},
		{
			testCaseName: "Negative: Failed to get bucket to delete",
			req: &csi.DeleteVolumeRequest{
				VolumeId: testVolumeID,
				Secrets:  testSecret,
			},
			driverStatsUtils: utils.NewFakeStatsUtilsImpl(utils.FakeStatsUtilsFuncStruct{
				BucketToDeleteFn: func(volumeID string) (string, error) {
					return "", errors.New("failed to get bucket to delete")
				},
			}),
			cosSession:   &s3client.FakeCOSSessionFactory{},
			expectedResp: &csi.DeleteVolumeResponse{},
			expectedErr:  nil,
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		lgr, teardown := GetTestLogger(t)
		defer teardown()

		controllerServer := &controllerServer{
			S3Driver: &S3Driver{
				iamEndpoint: constants.PublicIAMEndpoint,
			},
			Stats:      tc.driverStatsUtils,
			cosSession: tc.cosSession,
			Logger:     lgr,
		}
		actualResp, actualErr := controllerServer.DeleteVolume(ctx, tc.req)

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

func TestControllerPublishVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerPublishVolume(ctx, &csi.ControllerPublishVolumeRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestControllerUnpublishVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerUnpublishVolume(ctx, &csi.ControllerUnpublishVolumeRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestValidateVolumeCapabilities(t *testing.T) {
	testCases := []struct {
		testCaseName string
		req          *csi.ValidateVolumeCapabilitiesRequest
		expectedResp *csi.ValidateVolumeCapabilitiesResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successfully validated volume Capabilities",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeId: testVolumeID,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: volumeCapabilities[0],
						},
					},
				},
			},
			expectedResp: &csi.ValidateVolumeCapabilitiesResponse{
				Confirmed: &csi.ValidateVolumeCapabilitiesResponse_Confirmed{
					VolumeCapabilities: []*csi.VolumeCapability{
						{

							AccessMode: &csi.VolumeCapability_AccessMode{
								Mode: volumeCapabilities[0],
							},
						},
					},
				},
			},
			expectedErr: nil,
		},
		{
			testCaseName: "Negative: Volume ID is missing",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeId: "",
			},
			expectedResp: nil,
			expectedErr:  errors.New("Volume ID missing in request"),
		},
		{
			testCaseName: "Negative: Volume capabilities are missing",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeId: testVolumeID,
			},
			expectedResp: nil,
			expectedErr:  errors.New("Volume capabilities missing in request"),
		},
		{
			testCaseName: "Negative: Invalid Volume Capabilities",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeId: testVolumeID,
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
						},
					},
				},
			},
			expectedResp: &csi.ValidateVolumeCapabilitiesResponse{},
			expectedErr:  nil,
		},
	}

	for _, tc := range testCases {
		t.Log("Testcase being executed", zap.String("testcase", tc.testCaseName))

		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ValidateVolumeCapabilities(ctx, tc.req)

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

func TestListVolumes(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ListVolumes(ctx, &csi.ListVolumesRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestGetCapacity(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.GetCapacity(ctx, &csi.GetCapacityRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestControllerGetCapabilities(t *testing.T) {
	testCases := []struct {
		testCaseName string
		req          *csi.ControllerGetCapabilitiesRequest
		expectedResp *csi.ControllerGetCapabilitiesResponse
		expectedErr  error
	}{
		{
			testCaseName: "Positive: Successfully get controller capabilities",
			req:          &csi.ControllerGetCapabilitiesRequest{},
			expectedResp: &csi.ControllerGetCapabilitiesResponse{
				Capabilities: []*csi.ControllerServiceCapability{
					{
						Type: &csi.ControllerServiceCapability_Rpc{
							Rpc: &csi.ControllerServiceCapability_RPC{
								Type: controllerCapabilities[0],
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

		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerGetCapabilities(ctx, tc.req)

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

func TestCreateSnapshot(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.CreateSnapshot(ctx, &csi.CreateSnapshotRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestDeleteSnapshot(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.DeleteSnapshot(ctx, &csi.DeleteSnapshotRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestListSnapshots(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ListSnapshots(ctx, &csi.ListSnapshotsRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestControllerExpandVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerExpandVolume(ctx, &csi.ControllerExpandVolumeRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestControllerGetVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerGetVolume(ctx, &csi.ControllerGetVolumeRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}

func TestControllerModifyVolume(t *testing.T) {
	t.Run("UnImplemented Method", func(t *testing.T) {
		controllerServer := &controllerServer{}
		actualResp, actualErr := controllerServer.ControllerModifyVolume(ctx, &csi.ControllerModifyVolumeRequest{})
		assert.Nil(t, actualResp)
		assert.Error(t, actualErr)
		assert.Contains(t, actualErr.Error(), status.Error(codes.Unimplemented, "").Error())
	})
}
