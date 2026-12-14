package main

import (
	"fmt"
	"strconv"

	"go.uber.org/zap"
)

var (
	// Safe base directory for mount-s3 log files.
	s3MounterSafeLogDir = "/var/log/mount-s3"
	// Safe base directory for mount-s3 cache files.
	s3MounterSafeCacheDir = "/tmp"
)

// s3MounterArgs holds the args sent from the node server for mount-s3.
// This struct must match the s3MounterArgs in pkg/mounter/mounter-mount-s3.go
type s3MounterArgs struct {
	// Always set.
	AllowOther         string `json:"allow-other,omitempty"`
	AwsCredentialsFile string `json:"aws-credentials-file,omitempty"`
	AwsConfigFile      string `json:"aws-config-file,omitempty"`

	// SecretMap-sourced.
	EndpointURL string `json:"endpoint-url,omitempty"`
	Region      string `json:"region,omitempty"`

	// Identity.
	UID string `json:"uid,omitempty"`
	GID string `json:"gid,omitempty"`

	// Logging (translated from LogLevel).
	LogLevel     string `json:"log-level,omitempty"`
	LogDirectory string `json:"log-directory,omitempty"`

	// Cache.
	CacheDir string `json:"cache,omitempty"`

	// Write operations - conflict resolution applied when read-only is set.
	ReadOnly          string `json:"read-only,omitempty"`
	AllowDelete       string `json:"allow-delete,omitempty"`
	AllowOverwrite    string `json:"allow-overwrite,omitempty"`
	IncrementalUpload string `json:"incremental-upload,omitempty"`

	// ForcePathStyle is always true for IBM COS compatibility.
	ForcePathStyle string `json:"force-path-style,omitempty"`

	// Prefix is the folder inside the bucket to mount, ending in '/'.
	Prefix string `json:"prefix,omitempty"`

	// Passthrough flags — user-supplied flags not handled by structured fields.
	// Secret flags override SC flags when the same key appears in both.
	// These are already deduplicated by the node server before being sent here.
	Args []string `json:"args,omitempty"`
}

// PopulateArgsSlice builds the CLI args slice for mount-s3.
func (args s3MounterArgs) PopulateArgsSlice(bucket, targetPath string) ([]string, error) {
	result := []string{bucket, targetPath}

	// Block incremental-upload flag (causes data loss with IBM COS).
	// This flag uses multiple PutObject calls that overwrite each other,
	// resulting in ~75% data loss.
	if args.IncrementalUpload == "true" {
		logger.Warn("incremental-upload is not supported with IBM Cloud Object Storage, disabling")
		args.IncrementalUpload = ""
	}

	// Read-only priority resolution: suppress write-enabling flags.
	if args.ReadOnly == "true" {
		if args.AllowDelete == "true" {
			logger.Warn("read-only is set, clearing allow-delete")
			args.AllowDelete = ""
		}
		if args.AllowOverwrite == "true" {
			logger.Warn("read-only is set, clearing allow-overwrite")
			args.AllowOverwrite = ""
		}
	}

	if args.AllowOther == "true" {
		result = append(result, "--allow-other")
	}
	if args.ReadOnly == "true" {
		result = append(result, "--read-only")
	}
	if args.AllowDelete == "true" {
		result = append(result, "--allow-delete")
	}
	if args.AllowOverwrite == "true" {
		result = append(result, "--allow-overwrite")
	}
	if args.IncrementalUpload == "true" {
		result = append(result, "--incremental-upload")
	}
	if args.UID != "" {
		result = append(result, "--uid="+args.UID)
	}
	if args.GID != "" {
		result = append(result, "--gid="+args.GID)
	}
	if args.EndpointURL != "" {
		result = append(result, "--endpoint-url="+args.EndpointURL)
	}
	if args.Region != "" {
		result = append(result, "--region="+args.Region)
	}

	switch args.LogLevel {
	case "debug":
		result = append(result, "--debug")
	case "debug-crt":
		result = append(result, "--debug-crt")
	case "no-log":
		result = append(result, "--no-log")
	default:
		if args.LogLevel != "" {
			logger.Warn("unsupported log level for mount-s3, ignoring",
				zap.String("log-level", args.LogLevel),
				zap.String("supported", "debug, debug-crt, no-log"),
			)
		}
	}

	if args.LogDirectory != "" {
		result = append(result, "--log-directory="+args.LogDirectory)
	}
	if args.CacheDir != "" {
		result = append(result, "--cache="+args.CacheDir)
	}
	if args.ForcePathStyle == "true" {
		result = append(result, "--force-path-style")
	}
	if args.Prefix != "" {
		result = append(result, "--prefix="+args.Prefix)
	}

	// Passthrough flags appended last — already deduplicated by node server.
	result = append(result, args.Args...)

	return result, nil
}

// Validate checks that required fields are present and values are valid.
func (args s3MounterArgs) Validate(targetPath string) error {
	if err := pathValidator(targetPath); err != nil {
		return err
	}

	if args.AllowOther != "" {
		if isBool := isBoolString(args.AllowOther); !isBool {
			logger.Error("cannot convert value of allow-other into boolean", zap.Any("allow-other", args.AllowOther))
			return fmt.Errorf("cannot convert value of allow-other into boolean: %v", args.AllowOther)
		}
	}

	if args.AwsCredentialsFile == "" {
		logger.Error("aws-credentials-file is required for mount-s3")
		return fmt.Errorf("aws-credentials-file is required for mount-s3")
	}
	if args.AwsConfigFile == "" {
		logger.Error("aws-config-file is required for mount-s3")
		return fmt.Errorf("aws-config-file is required for mount-s3")
	}

	if args.ReadOnly != "" {
		if isBool := isBoolString(args.ReadOnly); !isBool {
			logger.Error("cannot convert value of read-only into boolean", zap.Any("read-only", args.ReadOnly))
			return fmt.Errorf("cannot convert value of read-only into boolean: %v", args.ReadOnly)
		}
	}
	if args.AllowDelete != "" {
		if isBool := isBoolString(args.AllowDelete); !isBool {
			logger.Error("cannot convert value of allow-delete into boolean", zap.Any("allow-delete", args.AllowDelete))
			return fmt.Errorf("cannot convert value of allow-delete into boolean: %v", args.AllowDelete)
		}
	}
	if args.AllowOverwrite != "" {
		if isBool := isBoolString(args.AllowOverwrite); !isBool {
			logger.Error("cannot convert value of allow-overwrite into boolean", zap.Any("allow-overwrite", args.AllowOverwrite))
			return fmt.Errorf("cannot convert value of allow-overwrite into boolean: %v", args.AllowOverwrite)
		}
	}
	if args.IncrementalUpload != "" {
		if isBool := isBoolString(args.IncrementalUpload); !isBool {
			logger.Error("cannot convert value of incremental-upload into boolean", zap.Any("incremental-upload", args.IncrementalUpload))
			return fmt.Errorf("cannot convert value of incremental-upload into boolean: %v", args.IncrementalUpload)
		}
	}

	if args.UID != "" {
		if _, err := strconv.Atoi(args.UID); err != nil {
			logger.Error("uid must be a valid integer", zap.String("uid", args.UID))
			return fmt.Errorf("uid must be a valid integer: %v", args.UID)
		}
	}
	if args.GID != "" {
		if _, err := strconv.Atoi(args.GID); err != nil {
			logger.Error("gid must be a valid integer", zap.String("gid", args.GID))
			return fmt.Errorf("gid must be a valid integer: %v", args.GID)
		}
	}
	if args.ForcePathStyle != "" {
		if isBool := isBoolString(args.ForcePathStyle); !isBool {
			logger.Error("cannot convert value of force-path-style into boolean", zap.Any("force-path-style", args.ForcePathStyle))
			return fmt.Errorf("cannot convert value of force-path-style into boolean: %v", args.ForcePathStyle)
		}
	}

	// ensureDir creates the directory if it does not exist, confined to its safe base.
	if args.CacheDir != "" {
		if err := ensureDir(args.CacheDir, s3MounterSafeCacheDir); err != nil {
			logger.Error("failed to create cache directory", zap.String("cache-dir", args.CacheDir), zap.Error(err))
			return fmt.Errorf("failed to create cache directory '%s': %w", args.CacheDir, err)
		}
	}
	if args.LogDirectory != "" {
		if err := ensureDir(args.LogDirectory, s3MounterSafeLogDir); err != nil {
			logger.Error("failed to create log directory", zap.String("log-dir", args.LogDirectory), zap.Error(err))
			return fmt.Errorf("failed to create log directory '%s': %w", args.LogDirectory, err)
		}
	}

	return nil
}
