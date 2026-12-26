package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

var ReadConfigFile = os.ReadFile

func validateRcloneConfigFile(configPath string) error {
	if configPath == "" {
		return nil
	}
	content, err := ReadConfigFile(configPath)
	if err != nil {
		return fmt.Errorf("cannot read rclone config file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	typeCount := 0
	sectionCount := 0

	for lineNum, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sectionCount++
			section := strings.TrimSpace(line[1 : len(line)-1])
			if section != "ibmcos" {
				return fmt.Errorf("invalid section [%s] in rclone config at line %d; only [ibmcos] is permitted", section, lineNum+1)
			}
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			k := strings.ToLower(strings.TrimSpace(parts[0]))
			v := strings.TrimSpace(parts[1])

			if k == "type" {
				typeCount++
				if strings.ToLower(v) != "s3" {
					return fmt.Errorf("invalid backend type %q in rclone config at line %d; only 's3' is permitted", v, lineNum+1)
				}
			}
		}
	}

	if sectionCount != 1 {
		return fmt.Errorf("expected exactly 1 section [ibmcos] in rclone config, found %d", sectionCount)
	}
	if typeCount != 1 {
		return fmt.Errorf("expected exactly 1 'type = s3' entry in rclone config, found %d", typeCount)
	}

	return nil
}

type RCloneArgs struct {
	AllowOther                 string `json:"allow-other,omitempty"`
	AllowRoot                  string `json:"allow-root,omitempty"`
	AsyncRead                  string `json:"async-read,omitempty"`
	AttrTimeout                string `json:"attr-timeout,omitempty"`
	BufferSize                 string `json:"buffer-size,omitempty"`
	BwLimit                    string `json:"bwlimit,omitempty"`
	BwLimitFile                string `json:"bwlimit-file,omitempty"`
	Checkers                   string `json:"checkers,omitempty"`
	ConfigPath                 string `json:"config,omitempty"`
	ContTimeout                string `json:"contimeout,omitempty"`
	Daemon                     string `json:"daemon,omitempty"`
	DaemonTimeout              string `json:"daemon-timeout,omitempty"`
	DaemonWait                 string `json:"daemon-wait,omitempty"`
	DefaultPermissions         string `json:"default-permissions,omitempty"`
	DirCacheTime               string `json:"dir-cache-time,omitempty"`
	DirectIO                   string `json:"direct-io,omitempty"`
	DisableHTTPKeepAlives      string `json:"disable-http-keep-alives,omitempty"`
	DisableHTTP2               string `json:"disable-http2,omitempty"`
	ExpectContinueTimeout      string `json:"expect-continue-timeout,omitempty"`
	FastList                   string `json:"fast-list,omitempty"`
	GID                        string `json:"gid,omitempty"`
	LogFile                    string `json:"log-file,omitempty"`
	LogLevel                   string `json:"log-level,omitempty"`
	LowLevelRetries            string `json:"low-level-retries,omitempty"`
	MaxBufferMemory            string `json:"max-buffer-memory,omitempty"`
	MaxConnections             string `json:"max-connections,omitempty"`
	MaxReadAhead               string `json:"max-read-ahead,omitempty"`
	MountCaseInsensitive       string `json:"mount-case-insensitive,omitempty"`
	MultiThreadChunkSize       string `json:"multi-thread-chunk-size,omitempty"`
	MultiThreadCutoff          string `json:"multi-thread-cutoff,omitempty"`
	MultiThreadStreams         string `json:"multi-thread-streams,omitempty"`
	MultiThreadWriteBufferSize string `json:"multi-thread-write-buffer-size,omitempty"`
	NoChecksum                 string `json:"no-checksum,omitempty"`
	NoGzipEncoding             string `json:"no-gzip-encoding,omitempty"`
	NoModificationTime         string `json:"no-modtime,omitempty"`
	NoSeek                     string `json:"no-seek,omitempty"`
	NoUnicodeNormalization     string `json:"no-unicode-normalization,omitempty"`
	PollInterval               string `json:"poll-interval,omitempty"`
	ReadOnly                   string `json:"read-only,omitempty"`
	Retries                    string `json:"retries,omitempty"`
	RetriesSleep               string `json:"retries-sleep,omitempty"`
	Timeout                    string `json:"timeout,omitempty"`
	TPSLimit                   string `json:"tpslimit,omitempty"`
	TPSLimitBurst              string `json:"tpslimit-burst,omitempty"`
	Transfers                  string `json:"transfers,omitempty"`
	UID                        string `json:"uid,omitempty"`
	UMask                      string `json:"umask,omitempty"`
	UseJSONLog                 string `json:"use-json-log,omitempty"`
	UseMmap                    string `json:"use-mmap,omitempty"`
	UseServerModtime           string `json:"use-server-modtime,omitempty"`
	VfsBlockNormDupes          string `json:"vfs-block-norm-dupes,omitempty"`
	VfsCacheMaxAge             string `json:"vfs-cache-max-age,omitempty"`
	VfsCacheMaxSize            string `json:"vfs-cache-max-size,omitempty"`
	VfsCacheMinFreeSpace       string `json:"vfs-cache-min-free-space,omitempty"`
	VfsCacheMode               string `json:"vfs-cache-mode,omitempty"`
	VfsCachePollInterval       string `json:"vfs-cache-poll-interval,omitempty"`
	VfsCaseInsensitive         string `json:"vfs-case-insensitive,omitempty"`
	VfsDiskSpaceTotalSize      string `json:"vfs-disk-space-total-size,omitempty"`
	VfsFastFingerprint         string `json:"vfs-fast-fingerprint,omitempty"`
	VfsHandleCaching           string `json:"vfs-handle-caching,omitempty"`
	VfsReadAhead               string `json:"vfs-read-ahead,omitempty"`
	VfsReadChunkSize           string `json:"vfs-read-chunk-size,omitempty"`
	VfsReadChunkSizeLimit      string `json:"vfs-read-chunk-size-limit,omitempty"`
	VfsReadChunkStreams        string `json:"vfs-read-chunk-streams,omitempty"`
	VfsReadWait                string `json:"vfs-read-wait,omitempty"`
	VfsRefresh                 string `json:"vfs-refresh,omitempty"`
	VfsUsedIsSize              string `json:"vfs-used-is-size,omitempty"`
	VfsWriteBack               string `json:"vfs-write-back,omitempty"`
	VfsWriteWait               string `json:"vfs-write-wait,omitempty"`
	WriteBackCache             string `json:"write-back-cache,omitempty"`
}

func (args RCloneArgs) PopulateArgsSlice(bucket, targetPath string) ([]string, error) {
	// Marshal to JSON
	raw, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}

	// Unmarshal into map[string]string
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}

	// Convert to key=value slice
	result := []string{"mount", bucket, targetPath}
	for k, v := range m {
		result = append(result, fmt.Sprintf("--%s=%v", k, v)) // --key=value
	}

	return result, nil // [mount, bucket, path, --key1=value1, --key2=value2, ...]
}

func (args RCloneArgs) Validate(targetPath string) error {
	if err := pathValidator(targetPath); err != nil {
		return err
	}

	// Check if value of allow-other parameter is boolean "true" or "false"
	if args.AllowOther != "" {
		if isBool := isBoolString(args.AllowOther); !isBool {
			logger.Error("cannot convert value of allow-other into boolean", zap.Any("allow-other", args.AllowOther))
			return fmt.Errorf("cannot convert value of allow-other into boolean: %v", args.AllowOther)
		}
	}

	// Check if value of allow-root parameter is boolean "true" or "false"
	if args.AllowRoot != "" {
		if isBool := isBoolString(args.AllowRoot); !isBool {
			logger.Error("cannot convert value of allow-root into boolean", zap.Any("allow-root", args.AllowRoot))
			return fmt.Errorf("cannot convert value of allow-root into boolean: %v", args.AllowRoot)
		}
	}

	// Check if value of async-read parameter is boolean "true" or "false"
	if args.AsyncRead != "" {
		if isBool := isBoolString(args.AsyncRead); !isBool {
			logger.Error("cannot convert value of async-read into boolean", zap.Any("async-read", args.AsyncRead))
			return fmt.Errorf("cannot convert value of async-read into boolean: %v", args.AsyncRead)
		}
	}

	// Check if rclone config file exists and is in the authorized directory
	if args.ConfigPath != "" {
		cleanConfig := filepath.Clean(args.ConfigPath)
		if !strings.HasPrefix(cleanConfig, "/var/lib/coscsi-config/") && !strings.HasPrefix(cleanConfig, "/var/data/coscsi-config/") {
			logger.Error("invalid config path location", zap.String("config", args.ConfigPath))
			return fmt.Errorf("invalid config path %q", args.ConfigPath)
		}
		if !strings.HasSuffix(cleanConfig, "/rclone.conf") {
			logger.Error("invalid config file name", zap.String("config", args.ConfigPath))
			return fmt.Errorf("invalid config file %q", args.ConfigPath)
		}
	}

	if exists, err := FileExists(args.ConfigPath); err != nil {
		logger.Error("error checking rclone config file existence")
		return fmt.Errorf("error checking rclone config file existence")
	} else if !exists {
		logger.Error("rclone config file not found")
		return fmt.Errorf("rclone config file not found")
	}

	if err := validateRcloneConfigFile(args.ConfigPath); err != nil {
		logger.Error("rclone config file validation failed", zap.Error(err))
		return fmt.Errorf("rclone config validation failed: %w", err)
	}

	// Check if value of daemon parameter is boolean "true" or "false"
	if args.Daemon != "" {
		if isBool := isBoolString(args.Daemon); !isBool {
			logger.Error("cannot convert value of daemon into boolean", zap.Any("daemon", args.Daemon))
			return fmt.Errorf("cannot convert value of daemon into boolean: %v", args.Daemon)
		}
	}

	// Check if uid is valid numeric string
	if args.UID != "" {
		if _, err := strconv.ParseUint(args.UID, 10, 32); err != nil {
			logger.Error("cannot convert value of uid into unsigned integer", zap.String("uid", args.UID))
			return fmt.Errorf("cannot convert value of uid into unsigned integer: %v", args.UID)
		}
	}

	// Check if gid is valid numeric string
	if args.GID != "" {
		if _, err := strconv.ParseUint(args.GID, 10, 32); err != nil {
			logger.Error("cannot convert value of gid into unsigned integer", zap.String("gid", args.GID))
			return fmt.Errorf("cannot convert value of gid into unsigned integer: %v", args.GID)
		}
	}

	// Check if value of direct-io parameter is boolean "true" or "false"
	if args.DirectIO != "" {
		if isBool := isBoolString(args.DirectIO); !isBool {
			logger.Error("cannot convert value of direct-io into boolean", zap.Any("direct-io", args.DirectIO))
			return fmt.Errorf("cannot convert value of direct-io into boolean: %v", args.DirectIO)
		}
	}

	// Check if value of no-modtime parameter is boolean "true" or "false"
	if args.NoModificationTime != "" {
		if isBool := isBoolString(args.NoModificationTime); !isBool {
			logger.Error("cannot convert value of no-modtime into boolean", zap.Any("no-modtime", args.NoModificationTime))
			return fmt.Errorf("cannot convert value of no-modtime into boolean: %v", args.NoModificationTime)
		}
	}

	// Check if value of read-only parameter is boolean "true" or "false"
	if args.ReadOnly != "" {
		if isBool := isBoolString(args.ReadOnly); !isBool {
			logger.Error("cannot convert value of read-only into boolean", zap.Any("read-only", args.ReadOnly))
			return fmt.Errorf("cannot convert value of read-only into boolean: %v", args.ReadOnly)
		}
	}

	// Check if value of vfs-refresh parameter is boolean "true" or "false"
	if args.VfsRefresh != "" {
		if isBool := isBoolString(args.VfsRefresh); !isBool {
			logger.Error("cannot convert value of vfs-refresh into boolean", zap.Any("vfs-refresh", args.VfsRefresh))
			return fmt.Errorf("cannot convert value of vfs-refresh into boolean: %v", args.VfsRefresh)
		}
	}

	// Check if value of write-back-cache parameter is boolean "true" or "false"
	if args.WriteBackCache != "" {
		if isBool := isBoolString(args.WriteBackCache); !isBool {
			logger.Error("cannot convert value of write-back-cache into boolean", zap.Any("write-back-cache", args.WriteBackCache))
			return fmt.Errorf("cannot convert value of write-back-cache into boolean: %v", args.WriteBackCache)
		}
	}

	return nil
}
