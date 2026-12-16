/*******************************************************************************
 * IBM Confidential
 * OCO Source Materials
 * IBM Cloud Kubernetes Service, 5737-D43
 * (C) Copyright IBM Corp. 2023 All Rights Reserved.
 * The source code for this program is not published or otherwise divested of
 * its trade secrets, irrespective of what has been deposited with
 * the U.S. Copyright Office.
 ******************************************************************************/

// Package mounter
package mounter

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/IBM/ibm-object-csi-driver/pkg/mounter/utils"
	"k8s.io/klog/v2"
)

// Mounter interface defined in mounter.go
// rcloneMounter Implements Mounter
type RcloneMounter struct {
	BucketName        string //From Secret in SC
	ObjectPath        string //From Secret in SC
	EndPoint          string //From Secret in SC
	LocConstraint     string //From Secret in SC
	AuthType          string
	AccessKeys        string
	serviceInstanceID string
	KpRootKeyCrn      string
	IAMEndpoint       string
	UID               string
	GID               string
	ReadOnly          bool
	MountOptions      []string
	MounterUtils      utils.MounterUtils
}

const (
	configFileName = "rclone.conf"
	remote         = "ibmcos"
	s3Type         = "s3"
	cosProvider    = "IBMCOS"
)

var (
	createConfigWrap = createConfig
	removeConfigFile = removeRcloneConfigFile
)

// rcloneServerKnownFlags is the set of flag names that correspond to typed
// fields on the cos-csi-mounter server's RCloneArgs struct (i.e. its json tags).
// Any CLI flag whose name is in this set is sent as its own key in the
// worker-node JSON payload. Any other CLI flag is dropped with a warning: the
// server has no free-form pass-through and its strict JSON decoder rejects
// unknown keys.
//
// This list must stay in sync with the json tags of RCloneArgs in
// cos-csi-mounter/server/rclone.go.
var rcloneServerKnownFlags = map[string]struct{}{
	"async-read":                     {},
	"attr-timeout":                   {},
	"buffer-size":                    {},
	"bwlimit":                        {},
	"bwlimit-file":                   {},
	"checkers":                       {},
	"contimeout":                     {},
	"daemon-timeout":                 {},
	"daemon-wait":                    {},
	"default-permissions":            {},
	"dir-cache-time":                 {},
	"direct-io":                      {},
	"disable-http-keep-alives":       {},
	"disable-http2":                  {},
	"expect-continue-timeout":        {},
	"fast-list":                      {},
	"log-level":                      {},
	"low-level-retries":              {},
	"max-buffer-memory":              {},
	"max-connections":                {},
	"max-read-ahead":                 {},
	"mount-case-insensitive":         {},
	"multi-thread-chunk-size":        {},
	"multi-thread-cutoff":            {},
	"multi-thread-streams":           {},
	"multi-thread-write-buffer-size": {},
	"no-checksum":                    {},
	"no-gzip-encoding":               {},
	"no-modtime":                     {},
	"no-seek":                        {},
	"no-unicode-normalization":       {},
	"poll-interval":                  {},
	"retries":                        {},
	"retries-sleep":                  {},
	"timeout":                        {},
	"tpslimit":                       {},
	"tpslimit-burst":                 {},
	"transfers":                      {},
	"use-json-log":                   {},
	"use-mmap":                       {},
	"use-server-modtime":             {},
	"vfs-block-norm-dupes":           {},
	"vfs-cache-max-age":              {},
	"vfs-cache-max-size":             {},
	"vfs-cache-min-free-space":       {},
	"vfs-cache-mode":                 {},
	"vfs-cache-poll-interval":        {},
	"vfs-case-insensitive":           {},
	"vfs-disk-space-total-size":      {},
	"vfs-fast-fingerprint":           {},
	"vfs-handle-caching":             {},
	"vfs-read-ahead":                 {},
	"vfs-read-chunk-size":            {},
	"vfs-read-chunk-size-limit":      {},
	"vfs-read-chunk-streams":         {},
	"vfs-read-wait":                  {},
	"vfs-refresh":                    {},
	"vfs-used-is-size":               {},
	"vfs-write-back":                 {},
	"vfs-write-wait":                 {},
	"write-back-cache":               {},
}

// rcloneForbiddenConfigKeys is the set of config keys that are forbidden from
// being specified in secret mountOptions (e.g., to prevent backend hijacking, credential tampering,
// or overriding driver-owned mount parameters).
var rcloneForbiddenConfigKeys = map[string]struct{}{
	"type":                     {},
	"provider":                 {},
	"endpoint":                 {},
	"access_key_id":            {},
	"secret_access_key":        {},
	"ibm_api_key":              {},
	"ibm_resource_instance_id": {},
	"ibm_iam_endpoint":         {},
	"location_constraint":      {},
	"env_auth":                 {},
	"v2_auth":                  {},
	"auth_type":                {},
	"client":                   {},
	"config":                   {},
	"log_file":                 {},
	"log-file":                 {},
	"read_only":                {},
	"read-only":                {},
	"uid":                      {},
	"gid":                      {},
	"daemon":                   {},
	"allow_other":              {},
	"allow-other":              {},
	"allow_root":               {},
	"allow-root":               {},
	"umask":                    {},
}

type RcloneMounterParams struct {
	SecretMap    map[string]string
	MountOptions []string
	MounterUtils utils.MounterUtils
	Gid          string
	ReadOnly     bool
}

// classifyRcloneParams splits a slice of "key=value" (or bare "key") mount-option
// strings into two groups using the following regex rules:
//
//   - CLI flags  → key starts with "--" (e.g. "--transfers=4")
//     OR key is a single-letter shorthand prefixed by "-" (e.g. "-v")
//
//   - Config-file opts → key contains "_" (e.g. "upload_concurrency=4")
//     OR key has no leading dash at all (e.g. "provider=IBMCOS")
//
// Each entry in the returned cliFlags slice is already in "--key=value" form
// (bare "--key" for boolean flags without a value).
// Each entry in configOpts is passed verbatim into rclone.conf.
func classifyRcloneParams(options []string) (configOpts []string, cliFlags []string) {
	// matches exactly "--word..." (double-dash)
	doubleDash := regexp.MustCompile(`^--`)
	// matches exactly "-<single letter>" (single-dash, one alpha/digit char)
	singleLetterFlag := regexp.MustCompile(`^-[a-zA-Z0-9]$`)

	for _, opt := range options {
		opt = strings.TrimSpace(opt)
		if opt == "" {
			continue
		}
		// Split on first "=" only so values may themselves contain "="
		parts := strings.SplitN(opt, "=", 2)
		key := strings.TrimSpace(parts[0])

		if doubleDash.MatchString(key) {
			// Already formatted as --key or --key=value
			cliFlags = append(cliFlags, opt)
		} else if singleLetterFlag.MatchString(key) {
			// Short flag: "-v" → pass as-is
			cliFlags = append(cliFlags, opt)
		} else {
			// Contains "_" or has no leading dash → config file opt
			configOpts = append(configOpts, opt)
		}
	}
	return
}

func NewRcloneMounter(params RcloneMounterParams) Mounter {
	secretMap := params.SecretMap
	mountOptions := params.MountOptions
	mounterUtils := params.MounterUtils
	klog.Info("-newRcloneMounter-")

	var (
		val       string
		check     bool
		accessKey string
		secretKey string
		apiKey    string
		serviceId string
		mounter   *RcloneMounter
	)

	mounter = &RcloneMounter{}

	if val, check = secretMap["cosEndpoint"]; check {
		mounter.EndPoint = val
	}
	if val, check = secretMap["locationConstraint"]; check {
		mounter.LocConstraint = val
	}
	if val, check = secretMap["bucketName"]; check {
		mounter.BucketName = val
	}
	if val, check = secretMap["objectPath"]; check {
		mounter.ObjectPath = val
	}
	if val, check = secretMap[constants.AccessKey]; check {
		accessKey = val
	}
	if val, check = secretMap[constants.SecretKey]; check {
		secretKey = val
	}
	if val, check = secretMap[constants.KpRootKeyCRN]; check {
		mounter.KpRootKeyCrn = val
	}
	if val, check = secretMap["iamEndpoint"]; check {
		mounter.IAMEndpoint = val
	}
	if val, check = secretMap[constants.ApiKey]; check {
		apiKey = val
	}
	if val, check = secretMap[constants.ServiceId]; check {
		serviceId = val
	}

	if apiKey != "" {
		mounter.AccessKeys = apiKey
		mounter.serviceInstanceID = serviceId
		mounter.AuthType = "iam"
	} else {
		mounter.AccessKeys = fmt.Sprintf("%s:%s", accessKey, secretKey)
		mounter.AuthType = "hmac"
	}

	// set uid and gid, if present in csi secret "data" section
	if secretMap["uid"] != "" {
		mounter.UID = secretMap["uid"]
	}
	if secretMap["gid"] != "" {
		mounter.GID = secretMap["gid"]
	}

	// override gid, based on fsGroup defined in securityContext of the workload pod, if defined
	if params.Gid != "" {
		mounter.GID = params.Gid
	}

	// if gid is set but uid is not, default uid to gid
	if mounter.GID != "" && mounter.UID == "" {
		mounter.UID = mounter.GID
	}

	// To mount the bucket in read-only mode based on PVC accessMode "ReadOnlyMany"
	mounter.ReadOnly = params.ReadOnly

	klog.Infof("newRcloneMounter args:\n\tbucketName: [%s]\n\tobjectPath: [%s]\n\tendPoint: [%s]\n\tlocationConstraint: [%s]\n\tauthType: [%s]",
		mounter.BucketName, mounter.ObjectPath, mounter.EndPoint, mounter.LocConstraint, mounter.AuthType)

	updatedOptions := updateMountOptions(mountOptions, secretMap)
	mounter.MountOptions = updatedOptions

	mounter.MounterUtils = mounterUtils

	return mounter
}

func updateMountOptions(dafaultMountOptions []string, secretMap map[string]string) []string {
	// mountOptsMap stores options keyed by the left-hand side of "key=value".
	// Bare flags (no "=") are stored with an empty-string value so they are
	// preserved and de-duplicated correctly.
	mountOptsMap := make(map[string]string)

	// Populate map from the driver/SC default options.
	// Use SplitN(..., 2) so values that contain "=" are kept intact,
	// and accept bare entries (e.g. "-v") without an "=" too.
	for _, e := range dafaultMountOptions {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			mountOptsMap[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		} else {
			// bare flag: "-v", "--no-modtime", etc.
			mountOptsMap[parts[0]] = ""
		}
	}

	stringData, ok := secretMap["mountOptions"]

	if !ok {
		klog.Infof("No new mountOptions found. Using default mountOptions: %v", dafaultMountOptions)
		return dafaultMountOptions
	}

	lines := strings.Split(stringData, "\n")

	// Merge secret mountOptions into the map, overriding defaults where keys collide.
	// Use SplitN(..., 2) so values containing "=" are preserved,
	// and bare flags (e.g. "-v", "--no-modtime") are accepted without "=".
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		normalizedKey := strings.ToLower(key)

		// Drop forbidden config keys (e.g. type=local)
		if _, forbidden := rcloneForbiddenConfigKeys[normalizedKey]; forbidden {
			klog.Warningf("Dropping forbidden mountOptions key: %s", key)
			continue
		}

		if len(parts) == 2 {
			mountOptsMap[key] = strings.TrimSpace(parts[1])
		} else {
			// bare flag — store with empty value
			mountOptsMap[key] = ""
		}
	}

	// Reconstruct the slice from the merged map.
	updatedOptions := make([]string, 0, len(mountOptsMap))
	for k, v := range mountOptsMap {
		if v == "" {
			updatedOptions = append(updatedOptions, k)
		} else {
			updatedOptions = append(updatedOptions, fmt.Sprintf("%s=%s", k, v))
		}
	}

	klog.Infof("Updated rclone Options: %v", updatedOptions)

	return updatedOptions
}

func (rclone *RcloneMounter) Mount(source string, target string) error {
	klog.Info("-RcloneMounter Mount-")
	klog.Infof("Mount args:\n\tsource: <%s>\n\ttarget: <%s>", source, target)
	var bucketName string
	var err error

	var configPath string
	if mountWorker {
		configPath = constants.MounterConfigPathOnHost
	} else {
		configPath = constants.MounterConfigPathOnPodRclone
	}

	// Classify freeform mountOptions: config-file lines vs CLI flags
	extraConfigOpts, extraCLIFlags := classifyRcloneParams(rclone.MountOptions)
	configPathWithVolID := path.Join(configPath, fmt.Sprintf("%x", sha256.Sum256([]byte(target))))
	if err = createConfigWrap(configPathWithVolID, rclone, extraConfigOpts); err != nil {
		klog.Errorf("RcloneMounter Mount: Cannot create rclone config file %v", err)
		return err
	}

	if rclone.ObjectPath != "" {
		trimmedPath := strings.TrimPrefix(rclone.ObjectPath, "/")
		bucketName = fmt.Sprintf("%s:%s/%s", remote, rclone.BucketName, trimmedPath)
	} else {
		bucketName = fmt.Sprintf("%s:%s", remote, rclone.BucketName)
	}

	args, wnOp := rclone.formulateMountOptions(bucketName, target, configPathWithVolID, extraCLIFlags)

	if mountWorker {
		klog.Info("Mount on Worker started...")

		mountReq := struct {
			Path    string            `json:"path"`
			Bucket  string            `json:"bucket"`
			Mounter string            `json:"mounter"`
			Args    map[string]string `json:"args"`
		}{
			Path:    target,
			Bucket:  bucketName,
			Mounter: constants.RClone,
			Args:    wnOp,
		}
		payloadBytes, err := json.Marshal(mountReq)
		if err != nil {
			klog.Errorf("Error marshalling mount request: %v", err)
			return err
		}

		err = mounterRequest(string(payloadBytes), "http://unix/api/cos/mount")
		if err != nil {
			klog.Error("failed to mount on  worker...", err)
			return err
		}
		return nil
	}
	klog.Info("NodeServer Mounting...")
	return rclone.MounterUtils.FuseMount(target, constants.RClone, args)
}

func (rclone *RcloneMounter) Unmount(target string) error {
	klog.Info("-RcloneMounter Unmount-")

	if mountWorker {
		klog.Info("Unmount on Worker started...")

		unmountReq := struct {
			Path string `json:"path"`
		}{
			Path: target,
		}
		payloadBytes, err := json.Marshal(unmountReq)
		if err != nil {
			klog.Errorf("Error marshalling unmount request: %v", err)
			return err
		}

		err = mounterRequest(string(payloadBytes), "http://unix/api/cos/unmount")
		if err != nil {
			klog.Error("failed to unmount on  worker...", err)
			return err
		}

		removeConfigFile(constants.MounterConfigPathOnHost, target)
		return nil
	}
	klog.Info("NodeServer Unmounting...")

	err := rclone.MounterUtils.FuseUnmount(target)
	if err != nil {
		return err
	}

	removeConfigFile(constants.MounterConfigPathOnPodRclone, target)
	return nil
}

// createConfig writes rclone.conf at configPathWithVolID.
// extraConfigLines are additional config-file lines (classified from MountOptions)
// that are appended after the identity/auth block.
func createConfig(configPathWithVolID string, rclone *RcloneMounter, extraConfigLines []string) error {
	var accessKey, secretKey, apiKey, envAuth, v2Auth string

	configParams := []string{
		"[" + remote + "]",
		"type = " + s3Type,
		"endpoint = " + rclone.EndPoint,
		"provider = " + cosProvider,
	}

	if rclone.AuthType == "hmac" {
		keys := strings.Split(rclone.AccessKeys, ":")
		accessKey = keys[0]
		secretKey = keys[1]
		envAuth = "true"
		v2Auth = "false"

		configParams = append(configParams, "access_key_id = "+accessKey)
		configParams = append(configParams, "secret_access_key = "+secretKey)

	} else {
		apiKey = rclone.AccessKeys
		v2Auth = "true"
		envAuth = "false"

		configParams = append(configParams, "ibm_api_key = "+apiKey)
		configParams = append(configParams, "ibm_resource_instance_id = "+rclone.serviceInstanceID)
	}

	configParams = append(configParams, "env_auth = "+envAuth)
	configParams = append(configParams, "v2_auth = "+v2Auth)

	if rclone.IAMEndpoint != "" {
		configParams = append(configParams, "ibm_iam_endpoint = "+rclone.IAMEndpoint)
	}

	if rclone.LocConstraint != "" {
		configParams = append(configParams, "location_constraint = "+rclone.LocConstraint)
	}

	// Append config-file lines classified from MountOptions (keys with "_" or no dash prefix).
	configParams = append(configParams, extraConfigLines...)

	if err := MakeDir(configPathWithVolID, 0755); // #nosec G301: used for rclone
	err != nil {
		klog.Errorf("RcloneMounter Mount: Cannot create directory %s: %v", configPathWithVolID, err)
		return err
	}

	configFile := path.Join(configPathWithVolID, configFileName)
	file, err := CreateFile(configFile) // #nosec G304 used for rclone
	if err != nil {
		klog.Errorf("RcloneMounter Mount: Cannot create file %s: %v", configFileName, err)
		return err
	}
	defer func() {
		if err = file.Close(); err != nil {
			klog.Errorf("RcloneMounter Mount: Cannot close file %s: %v", configFileName, err)
		}
	}()

	err = Chmod(configFile, 0644) // #nosec G302: used for rclone
	if err != nil {
		klog.Errorf("RcloneMounter Mount: Cannot change permissions on file  %s: %v", configFileName, err)
		return err
	}

	klog.Info("-Rclone writing to config-")
	datawriter := bufio.NewWriter(file)
	for _, line := range configParams {
		_, err = datawriter.WriteString(line + "\n")
		if err != nil {
			klog.Errorf("RcloneMounter Mount: Could not write to config file: %v", err)
			return err
		}
	}
	err = datawriter.Flush()
	if err != nil {
		return err
	}
	klog.Info("-Rclone created rclone config file-")
	return nil
}

// formulateMountOptions builds the final CLI args (nodeServerOp) and the
// worker-node map (workerNodeOp) sent to cos-csi-mounter.
// extraCLIFlags contains already-prefixed "--key=value" strings classified
// from MountOptions by classifyRcloneParams; they are appended verbatim.
func (rclone *RcloneMounter) formulateMountOptions(bucket, target, configPathWithVolID string, extraCLIFlags []string) (nodeServerOp []string, workerNodeOp map[string]string) {
	nodeServerOp = []string{
		"mount",
		bucket,
		target,
		"--allow-other",
		"--daemon",
		"--config=" + configPathWithVolID + "/" + configFileName,
		"--log-file=/var/log/rclone.log",
		"--vfs-cache-mode=writes",
	}

	workerNodeOp = map[string]string{
		"allow-other":    "true",
		"daemon":         "true",
		"config":         configPathWithVolID + "/" + configFileName,
		"log-file":       "/var/log/rclone.log",
		"vfs-cache-mode": "writes",
	}

	if rclone.GID != "" {
		nodeServerOp = append(nodeServerOp, "--gid="+rclone.GID)
		workerNodeOp["gid"] = rclone.GID
	}
	if rclone.UID != "" {
		nodeServerOp = append(nodeServerOp, "--uid="+rclone.UID)
		workerNodeOp["uid"] = rclone.UID
	}
	if rclone.ReadOnly {
		nodeServerOp = append(nodeServerOp, "--read-only")
		workerNodeOp["read-only"] = "true"
	}

	// Append extra CLI flags classified from MountOptions (keys with "--" or single "-<letter>").
	//
	// Only flags whose name is in rcloneServerKnownFlags are accepted: each maps to
	// a typed field on the server's RCloneArgs struct and is sent as an individual
	// JSON key in the worker-node payload. Any other flag is dropped, from both
	// the worker payload and the local CLI args, so it never reaches rclone.
	for _, flag := range extraCLIFlags {
		// Strip leading dashes and split on first "=" to get the flag name.
		stripped := strings.TrimPrefix(flag, "--")
		stripped = strings.TrimPrefix(stripped, "-")
		parts := strings.SplitN(stripped, "=", 2)
		flagName := parts[0]

		if _, isKnown := rcloneServerKnownFlags[flagName]; !isKnown {
			klog.Warningf("Dropping unsupported rclone mount option: %s", flagName)
			continue
		}

		nodeServerOp = append(nodeServerOp, flag)
		// Known field: set/override the entry in workerNodeOp.
		if len(parts) == 2 {
			workerNodeOp[flagName] = parts[1]
		} else {
			workerNodeOp[flagName] = "true"
		}
	}

	return
}

func removeRcloneConfigFile(configPath, target string) {
	configPathWithVolID := path.Join(configPath, fmt.Sprintf("%x", sha256.Sum256([]byte(target))))

	for retry := 1; retry <= maxRetries; retry++ {
		_, err := Stat(configPathWithVolID)
		if err != nil {
			if os.IsNotExist(err) {
				klog.Infof("removeRcloneConfigFile: Config file directory does not exist: %s", configPathWithVolID)
				return
			}
			klog.Errorf("removeRcloneConfigFile: Attempt %d - Failed to stat path %s: %v", retry, configPathWithVolID, err)
			time.Sleep(constants.Interval)
			continue
		}
		err = RemoveAll(configPathWithVolID)
		if err != nil {
			klog.Errorf("removeRcloneConfigFile: Attempt %d - Failed to remove config file path %s: %v", retry, configPathWithVolID, err)
			time.Sleep(constants.Interval)
			continue
		}
		klog.Infof("removeRcloneConfigFile: Successfully removed config file path: %s", configPathWithVolID)
		return
	}
	klog.Errorf("removeRcloneConfigFile: Failed to remove config file path after %d attempts", maxRetries)
}
