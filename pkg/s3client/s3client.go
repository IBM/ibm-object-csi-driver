/**
 * Copyright 2021 IBM Corp.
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

package s3client

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IBM/go-sdk-core/v5/core"
	rc "github.com/IBM/ibm-cos-sdk-go-config/v2/resourceconfigurationv1"
	"github.com/IBM/ibm-cos-sdk-go-v2/aws"
	"github.com/IBM/ibm-cos-sdk-go-v2/credentials"
	"github.com/IBM/ibm-cos-sdk-go-v2/credentials/ibmiam"
	"github.com/IBM/ibm-cos-sdk-go-v2/service/s3"
	"github.com/IBM/ibm-cos-sdk-go-v2/service/s3/types"
	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/aws/smithy-go"
	"go.uber.org/zap"
)

// ObjectStorageCredentials holds credentials for accessing an object storage service
type ObjectStorageCredentials struct {
	//AuthType
	AuthType string
	// AccessKey is the account identifier in AWS authentication
	AccessKey string
	// SecretKey is the "password" in AWS authentication
	SecretKey string
	// APIKey is the "password" in IBM IAM authentication
	APIKey string
	// ServiceInstanceID is the account identifier in IBM IAM authentication
	ServiceInstanceID string
	// KpRootKeyCrn
	KpRootKeyCRN string
	//IAMEndpoint ...
	IAMEndpoint string
}

// ObjectStorageSession is an interface of an object store session
type ObjectStorageSession interface {
	// CheckBucketAccess method check that a bucket can be accessed
	CheckBucketAccess(bucket string) error

	// CheckObjectPathExistence method checks that object-path exists inside bucket
	CheckObjectPathExistence(bucket, objectpath string) (bool, error)

	// CreateBucket methods creates a new bucket
	CreateBucket(bucket, kpRootKeyCrn string) (string, error)

	// DeleteBucket methods deletes a bucket (with all of its objects)
	DeleteBucket(bucket string) error

	SetBucketVersioning(bucket string, enable bool) error

	UpdateQuotaLimit(quota int64, apiKey, bucketName, cosEndpoint, iamEndpoint string) error
}

// COSSessionFactory represents a COS (S3) session factory
type COSSessionFactory struct{}

// ObjectStorageSessionFactory is an interface of an object store session factory
type ObjectStorageSessionFactory interface {
	// NewObjectStorageBackend method creates a new object store session
	NewObjectStorageSession(endpoint, locationConstraint string, creds *ObjectStorageCredentials, lgr *zap.Logger) ObjectStorageSession
}

var _ ObjectStorageSessionFactory = &COSSessionFactory{}

// COSSession represents a COS (S3) session
type COSSession struct {
	logger          *zap.Logger
	svc             s3API
	rcClientFactory rcClientFactory
}

func NewObjectStorageSessionFactory() *COSSessionFactory {
	return &COSSessionFactory{}
}

type s3API interface {
	HeadBucket(ctx context.Context, input *s3.HeadBucketInput, optFns ...func(*s3.Options)) (*s3.HeadBucketOutput, error)
	CreateBucket(ctx context.Context, input *s3.CreateBucketInput, optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	ListObjects(ctx context.Context, input *s3.ListObjectsInput, optFns ...func(*s3.Options)) (*s3.ListObjectsOutput, error)
	ListObjectsV2(ctx context.Context, input *s3.ListObjectsV2Input, optFns ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
	DeleteBucket(ctx context.Context, input *s3.DeleteBucketInput, optFns ...func(*s3.Options)) (*s3.DeleteBucketOutput, error)
	PutBucketVersioning(ctx context.Context, input *s3.PutBucketVersioningInput, optFns ...func(*s3.Options)) (*s3.PutBucketVersioningOutput, error)
}

type rcAPI interface {
	UpdateBucketConfig(options *rc.UpdateBucketConfigOptions) (*core.DetailedResponse, error)
}

type rcClientFactory interface {
	NewResourceConfigurationV1(options *rc.ResourceConfigurationV1Options) (rcAPI, error)
}

type defaultRCClientFactory struct{}

func (f *defaultRCClientFactory) NewResourceConfigurationV1(options *rc.ResourceConfigurationV1Options) (rcAPI, error) {
	return rc.NewResourceConfigurationV1(options)
}

func (s *COSSession) CheckBucketAccess(bucket string) error {
	_, err := s.svc.HeadBucket(context.Background(), &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	return err
}

func (s *COSSession) CheckObjectPathExistence(bucket string, objectpath string) (bool, error) {
	s.logger.Info("CheckObjectPathExistence args", zap.String("bucket", bucket), zap.String("objectpath", objectpath))
	objectpath = strings.TrimPrefix(objectpath, "/")
	if !strings.HasSuffix(objectpath, "/") {
		objectpath = objectpath + "/"
	}
	resp, err := s.svc.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
		Bucket:  aws.String(bucket),
		MaxKeys: aws.Int32(1),
		Prefix:  aws.String(objectpath),
	})
	if err != nil {
		s.logger.Error("cannot list bucket", zap.String("bucket", bucket))
		return false, fmt.Errorf("cannot list bucket '%s': %v", bucket, err)
	}
	if len(resp.Contents) == 1 {
		object := *(resp.Contents[0].Key)
		if (object == objectpath) || (strings.TrimSuffix(object, "/") == objectpath) {
			return true, nil
		}
	}
	return false, nil
}

func (s *COSSession) CreateBucket(bucket, kpRootKeyCrn string) (res string, err error) {
	input := &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	}
	if kpRootKeyCrn != "" {
		input.IBMSSEKPCustomerRootKeyCrn = aws.String(kpRootKeyCrn)
		input.IBMSSEKPEncryptionAlgorithm = aws.String(constants.KPEncryptionAlgorithm)
	}

	_, err = s.svc.CreateBucket(context.Background(), input)
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "BucketAlreadyOwnedByYou" || apiErr.ErrorCode() == "BucketAlreadyExists") {
			s.logger.Warn("bucket already exists", zap.String("bucket", bucket))
			return fmt.Sprintf("bucket '%s' already exists", bucket), nil
		}
		return "", err
	}

	return "", nil
}

func (s *COSSession) DeleteBucket(bucket string) error {
	resp, err := s.svc.ListObjects(context.Background(), &s3.ListObjectsInput{
		Bucket: aws.String(bucket),
	})

	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NoSuchBucket" {
			s.logger.Warn("bucket already deleted", zap.String("bucket", bucket))
			return nil
		}

		return fmt.Errorf("cannot list bucket '%s': %v", bucket, err)
	}

	for _, key := range resp.Contents {
		_, err = s.svc.DeleteObject(context.Background(), &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    key.Key,
		})

		if err != nil {
			return fmt.Errorf("cannot delete object %s/%s: %v", bucket, *key.Key, err)
		}
	}

	_, err = s.svc.DeleteBucket(context.Background(), &s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	})

	return err
}

func (s *COSSession) SetBucketVersioning(bucket string, enable bool) error {
	status := types.BucketVersioningStatusSuspended
	if enable {
		status = types.BucketVersioningStatusEnabled
	}
	s.logger.Info("Setting versioning for bucket", zap.String("bucket", bucket), zap.Bool("enable", enable))
	_, err := s.svc.PutBucketVersioning(context.Background(), &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucket),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: status,
		},
	})
	if err != nil {
		s.logger.Error("Failed to set versioning", zap.String("bucket", bucket), zap.Bool("enable", enable), zap.Error(err))
		return fmt.Errorf("failed to set versioning to %v for bucket '%s': %v", enable, bucket, err)
	}
	s.logger.Info("Versioning set successfully for bucket", zap.String("bucket", bucket), zap.Bool("enable", enable))
	return nil
}

func NewS3Client(lgr *zap.Logger) (ObjectStorageSession, error) {
	cosSession := new(COSSession)
	cosSession.logger = lgr
	lgr.Info("--NewS3Client--")
	return cosSession, nil
}

// NewObjectStorageSession method creates a new object store session
func (s *COSSessionFactory) NewObjectStorageSession(endpoint, locationConstraint string, creds *ObjectStorageCredentials, lgr *zap.Logger) ObjectStorageSession {
	var sdkCreds aws.CredentialsProvider
	if creds.AuthType == "iam" {
		sdkCreds = ibmiam.NewStaticCredentials(creds.IAMEndpoint+"/identity/token", creds.APIKey, creds.ServiceInstanceID)
	} else {
		sdkCreds = credentials.NewStaticCredentialsProvider(creds.AccessKey, creds.SecretKey, "")
	}

	cfg := aws.Config{
		Region:      locationConstraint,
		Credentials: sdkCreds,
	}

	svc := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})

	return &COSSession{
		svc:             svc,
		logger:          lgr,
		rcClientFactory: &defaultRCClientFactory{},
	}
}

func (s *COSSession) UpdateQuotaLimit(quota int64, apiKey, bucketName, cosEndpoint, iamEndpoint string) error {
	var configEndpoint string
	if strings.Contains(strings.ToLower(cosEndpoint), "private") {
		configEndpoint = constants.ResourceConfigEPPrivate
	} else {
		configEndpoint = constants.ResourceConfigEPDirect
	}

	iamTokenURL := iamEndpoint + "/identity/token"

	authenticator := &core.IamAuthenticator{
		ApiKey: apiKey,
		URL:    iamTokenURL,
	}

	service, err := s.rcClientFactory.NewResourceConfigurationV1(&rc.ResourceConfigurationV1Options{
		Authenticator: authenticator,
		URL:           configEndpoint,
	})
	if err != nil {
		return fmt.Errorf("failed to create resource configuration service: %w", err)
	}

	bucketPatch := make(map[string]interface{})
	bucketPatch["hard_quota"] = core.Int64Ptr(quota)

	options := &rc.UpdateBucketConfigOptions{
		Bucket:      core.StringPtr(bucketName),
		BucketPatch: bucketPatch,
	}

	_, err = service.UpdateBucketConfig(options)
	if err != nil {
		return fmt.Errorf("failed to update quota for bucket %s to %d bytes: %w", bucketName, quota, err)
	}

	return nil
}
