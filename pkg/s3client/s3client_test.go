package s3client

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	rc "github.com/IBM/ibm-cos-sdk-go-config/v2/resourceconfigurationv1"
	"github.com/IBM/ibm-cos-sdk-go-v2/service/s3"
	"github.com/IBM/ibm-cos-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type fakeS3API struct {
	ErrHeadBucket          error
	ErrCreateBucket        error
	ErrListObjects         error
	ErrListObjectsV2       error
	ErrDeleteObject        error
	ErrDeleteBucket        error
	ObjectPath             string
	ErrPutBucketVersioning error
}

type fakeRCAPI struct {
	ErrUpdateBucketConfig error
}

func (f *fakeRCAPI) UpdateBucketConfig(options *rc.UpdateBucketConfigOptions) (*core.DetailedResponse, error) {
	return &core.DetailedResponse{}, f.ErrUpdateBucketConfig
}

type fakeRCClientFactory struct {
	ErrNewClient error
	ReturnClient rcAPI
}

func (f *fakeRCClientFactory) NewResourceConfigurationV1(options *rc.ResourceConfigurationV1Options) (rcAPI, error) {
	if f.ErrNewClient != nil {
		return nil, f.ErrNewClient
	}
	return f.ReturnClient, nil
}

const (
	errFooMsg              = "foo"
	testBucket             = "test-bucket"
	testLocationConstraint = "location"
	testKpRootKeyCrn       = "test-kp-root-key-crn"
	testObjectPath         = "/test/object-path"
	testEndpoint           = "test-endpoint"
	testRegion             = "test-region"
	testAccessKey          = "akey"
	testSecretKey          = "skey"
	testAPIKey             = "apikey"
	testServiceInstanceID  = "sid"
	testIAMEndpoint        = "https://test-iam-endpoint"
)

var (
	testObject = "test-object"
	errFoo     = errors.New(errFooMsg)
)

func (a *fakeS3API) HeadBucket(ctx context.Context, input *s3.HeadBucketInput, optFns ...func(*s3.Options)) (*s3.HeadBucketOutput, error) {
	return nil, a.ErrHeadBucket
}

func (a *fakeS3API) CreateBucket(ctx context.Context, input *s3.CreateBucketInput, optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {
	return nil, a.ErrCreateBucket
}

func (a *fakeS3API) PutBucketVersioning(ctx context.Context, input *s3.PutBucketVersioningInput, optFns ...func(*s3.Options)) (*s3.PutBucketVersioningOutput, error) {
	return &s3.PutBucketVersioningOutput{}, a.ErrPutBucketVersioning
}

func (a *fakeS3API) ListObjects(ctx context.Context, input *s3.ListObjectsInput, optFns ...func(*s3.Options)) (*s3.ListObjectsOutput, error) {
	return &s3.ListObjectsOutput{
		Contents: []types.Object{{Key: &testObject}},
	}, a.ErrListObjects
}

func (a *fakeS3API) ListObjectsV2(ctx context.Context, input *s3.ListObjectsV2Input, optFns ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	return &s3.ListObjectsV2Output{
		Contents: []types.Object{{Key: &testObject}},
	}, a.ErrListObjectsV2
}

func (a *fakeS3API) DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	return nil, a.ErrDeleteObject
}

func (a *fakeS3API) DeleteBucket(ctx context.Context, input *s3.DeleteBucketInput, optFns ...func(*s3.Options)) (*s3.DeleteBucketOutput, error) {
	return nil, a.ErrDeleteBucket
}

func getSession(svc s3API) ObjectStorageSession {
	return &COSSession{
		logger: zap.NewNop(),
		svc:    svc,
	}
}

func getSessionWithRCFactory(svc s3API, factory rcClientFactory) ObjectStorageSession {
	return &COSSession{
		logger:          zap.NewNop(),
		svc:             svc,
		rcClientFactory: factory,
	}
}

func Test_NewObjectStorageSession_Positive(t *testing.T) {
	f := &COSSessionFactory{}
	sess := f.NewObjectStorageSession(testEndpoint, testRegion, &ObjectStorageCredentials{AccessKey: testAccessKey, SecretKey: testSecretKey}, zap.NewNop())
	assert.NotNil(t, sess)
}

func Test_NewObjectStorageIAMSession_Positive(t *testing.T) {
	f := &COSSessionFactory{}
	sess := f.NewObjectStorageSession(testEndpoint, testRegion,
		&ObjectStorageCredentials{ServiceInstanceID: testServiceInstanceID, APIKey: testAPIKey, IAMEndpoint: testIAMEndpoint}, zap.NewNop())
	assert.NotNil(t, sess)
}

func Test_CheckBucketAccess_Error(t *testing.T) {
	sess := getSession(&fakeS3API{ErrHeadBucket: errFoo})
	err := sess.CheckBucketAccess(testBucket)
	assert.Error(t, err)
	assert.EqualError(t, err, errFooMsg)
}

func Test_CheckBucketAccess_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{})
	err := sess.CheckBucketAccess(testBucket)
	assert.NoError(t, err)
}

func Test_CheckObjectPathExistence_Positive(t *testing.T) {
	testObject = strings.TrimPrefix(testObjectPath, "/")
	testObject = testObject + "/"
	sess := getSession(&fakeS3API{ObjectPath: testObject})
	exist, err := sess.CheckObjectPathExistence(testBucket, testObjectPath)
	assert.NoError(t, err)
	assert.Equal(t, exist, true)
}

func Test_CheckObjectPathExistence_WithoutSuffix(t *testing.T) {
	testObject = strings.TrimPrefix(testObjectPath, "/")
	sess := getSession(&fakeS3API{ObjectPath: testObject})
	exist, err := sess.CheckObjectPathExistence(testBucket, testObjectPath)
	assert.NoError(t, err)
	assert.Equal(t, exist, false)
}

func Test_CheckObjectPathExistence_PathNotFound(t *testing.T) {
	sess := getSession(&fakeS3API{ObjectPath: "test/object-path-xxxx"})
	testObject = "test/object-path-xxxx"
	exist, err := sess.CheckObjectPathExistence(testBucket, testObjectPath)
	assert.NoError(t, err)
	assert.Equal(t, exist, false)
}

func Test_CheckObjectPathExistence_Error(t *testing.T) {
	sess := getSession(&fakeS3API{ErrListObjectsV2: errFoo})
	_, err := sess.CheckObjectPathExistence(testBucket, testObjectPath)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "cannot list bucket")
	}
}

func Test_CreateBucketAccess_Error(t *testing.T) {
	sess := getSession(&fakeS3API{ErrCreateBucket: errFoo})
	_, err := sess.CreateBucket(testBucket, testKpRootKeyCrn)
	if assert.Error(t, err) {
		assert.EqualError(t, err, errFooMsg)
	}
}

func Test_CreateBucketAccess_BucketAlreadyExists_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{ErrCreateBucket: &smithy.GenericAPIError{Code: "BucketAlreadyOwnedByYou", Message: "Bucket already owned by you"}})
	_, err := sess.CreateBucket(testBucket, testKpRootKeyCrn)
	assert.NoError(t, err)
}

func Test_CreateBucket_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{})
	_, err := sess.CreateBucket(testBucket, testKpRootKeyCrn)
	assert.NoError(t, err)
}

func Test_SetBucketVersioning_True_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{})
	err := sess.SetBucketVersioning(testBucket, true)
	assert.NoError(t, err)
}

func Test_SetBucketVersioning_False_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{})
	err := sess.SetBucketVersioning(testBucket, false)
	assert.NoError(t, err)
}

func Test_SetBucketVersioning_Error(t *testing.T) {
	sess := getSession(&fakeS3API{ErrPutBucketVersioning: errFoo})
	err := sess.SetBucketVersioning(testBucket, true)
	if assert.Error(t, err) {
		assert.EqualError(t, err, "failed to set versioning to true for bucket 'test-bucket': foo")
	}
}

func Test_DeleteBucket_BucketAlreadyDeleted_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{ErrListObjects: &smithy.GenericAPIError{Code: "NoSuchBucket", Message: "The specified bucket does not exist"}})
	err := sess.DeleteBucket(testBucket)
	assert.NoError(t, err)
}

func Test_DeleteBucket_ListObjectsError(t *testing.T) {
	sess := getSession(&fakeS3API{ErrListObjects: errFoo})
	err := sess.DeleteBucket(testBucket)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "cannot list bucket")
	}
}

func Test_DeleteBucket_DeleteObjectError(t *testing.T) {
	sess := getSession(&fakeS3API{ErrDeleteObject: errFoo})
	err := sess.DeleteBucket(testBucket)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "cannot delete object")
	}
}

func Test_DeleteBucket_Error(t *testing.T) {
	sess := getSession(&fakeS3API{ErrDeleteBucket: errFoo})
	err := sess.DeleteBucket(testBucket)
	if assert.Error(t, err) {
		assert.EqualError(t, err, errFooMsg)
	}
}

func Test_DeleteBucket_Positive(t *testing.T) {
	sess := getSession(&fakeS3API{})
	err := sess.DeleteBucket(testBucket)
	assert.NoError(t, err)
}

func Test_UpdateQuotaLimit_Positive(t *testing.T) {
	factory := &fakeRCClientFactory{
		ReturnClient: &fakeRCAPI{},
	}
	sess := getSessionWithRCFactory(&fakeS3API{}, factory)
	err := sess.UpdateQuotaLimit(1073741824, testAPIKey, testBucket, testEndpoint, testIAMEndpoint)
	assert.NoError(t, err)
}

func Test_UpdateQuotaLimit_ClientCreationError(t *testing.T) {
	factory := &fakeRCClientFactory{
		ErrNewClient: errFoo,
	}
	sess := getSessionWithRCFactory(&fakeS3API{}, factory)
	err := sess.UpdateQuotaLimit(1073741824, testAPIKey, testBucket, testEndpoint, testIAMEndpoint)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create resource configuration service")
}

func Test_UpdateQuotaLimit_UpdateError(t *testing.T) {
	factory := &fakeRCClientFactory{
		ReturnClient: &fakeRCAPI{ErrUpdateBucketConfig: errFoo},
	}
	sess := getSessionWithRCFactory(&fakeS3API{}, factory)
	err := sess.UpdateQuotaLimit(1073741824, testAPIKey, testBucket, testEndpoint, testIAMEndpoint)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update quota for bucket")
}

func Test_UpdateQuotaLimit_PrivateEndpoint_Positive(t *testing.T) {
	factory := &fakeRCClientFactory{
		ReturnClient: &fakeRCAPI{},
	}
	sess := getSessionWithRCFactory(&fakeS3API{}, factory)
	err := sess.UpdateQuotaLimit(1073741824, testAPIKey, testBucket, "https://s3.private.us-south.cloud-object-storage.appdomain.cloud", testIAMEndpoint)
	assert.NoError(t, err)
}
