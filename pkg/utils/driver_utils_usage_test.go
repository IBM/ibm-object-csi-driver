package utils

import (
	"testing"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/stretchr/testify/assert"
)

func TestResolveBucketUsageParams(t *testing.T) {
	testCases := []struct {
		name        string
		attrs       map[string]string
		secret      map[string][]byte
		defaultIAM  string
		wantBucket  string
		wantTokenEP string
	}{
		{
			name:        "PV values win over secret",
			attrs:       map[string]string{"bucketName": "pv-bucket", "iamEndpoint": "https://pv-iam"},
			secret:      map[string][]byte{"bucketName": []byte("secret-bucket"), "iamEndpoint": []byte("https://secret-iam")},
			defaultIAM:  "https://default-iam",
			wantBucket:  "pv-bucket",
			wantTokenEP: "https://pv-iam/identity/token",
		},
		{
			name:        "driver-created temp bucket exists only in PV; secret has none; default IAM endpoint used",
			attrs:       map[string]string{"bucketName": "s3fs2026-temp-bucket"},
			secret:      map[string][]byte{},
			defaultIAM:  "https://custom.iam.example.com",
			wantBucket:  "s3fs2026-temp-bucket",
			wantTokenEP: "https://custom.iam.example.com/identity/token",
		},
		{
			name:        "falls back to secret when PV has none",
			attrs:       map[string]string{},
			secret:      map[string][]byte{"bucketName": []byte("secret-bucket"), "iamEndpoint": []byte("https://secret-iam")},
			defaultIAM:  "https://default-iam",
			wantBucket:  "secret-bucket",
			wantTokenEP: "https://secret-iam/identity/token",
		},
		{
			name:        "falls back to default IAM endpoint when PV and secret have none",
			attrs:       map[string]string{"bucketName": "pv-bucket"},
			secret:      nil,
			defaultIAM:  "https://custom.iam.example.com",
			wantBucket:  "pv-bucket",
			wantTokenEP: "https://custom.iam.example.com/identity/token",
		},
		{
			name:        "trailing slash on iamEndpoint is not doubled",
			attrs:       map[string]string{"bucketName": "b", "iamEndpoint": "https://pv-iam/"},
			secret:      nil,
			defaultIAM:  "",
			wantBucket:  "b",
			wantTokenEP: "https://pv-iam/identity/token",
		},
		{
			name:        "nothing known: empty bucket, default private IAM token URL",
			attrs:       nil,
			secret:      nil,
			defaultIAM:  "",
			wantBucket:  "",
			wantTokenEP: constants.IAMEP,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bucket, tokenURL := resolveBucketUsageParams(tc.attrs, tc.secret, tc.defaultIAM)
			assert.Equal(t, tc.wantBucket, bucket)
			assert.Equal(t, tc.wantTokenEP, tokenURL)
		})
	}
}

func TestFetchSecret_EmptySecretName(t *testing.T) {
	su := &DriverStatsUtils{}
	secret, err := fetchSecret("", "default", su)
	assert.Nil(t, secret)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "secret details not found in the PV")
}
