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
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/IBM/ibm-object-csi-driver/pkg/mounter/utils"
	pkgutils "github.com/IBM/ibm-object-csi-driver/pkg/utils"
	"k8s.io/klog/v2"
)

// Mounter interface defined in mounter.go
// s3fsMounter Implements Mounter
type S3fsMounter struct {
	BucketName    string //From Secret in SC
	ObjectPath    string //From Secret in SC
	EndPoint      string //From Secret in SC
	LocConstraint string //From Secret in SC
	AuthType      string
	AccessKeys    string
	IAMEndpoint   string
	KpRootKeyCrn  string
	MountOptions  []string
	AddMountParam string
	MounterUtils  utils.MounterUtils
}

const (
	passFile   = ".passwd-s3fs" // #nosec G101: not password
	maxRetries = 3

	// compatDirOpt makes s3fs treat directories without a "dir/" object as directories;
	// enabled by default when objectPath is used
	compatDirOpt = "compat_dir"
)

var (
	writePassWrap = writePass
	removeFile    = removeS3FSCredFile
)

type S3fsMounterParams struct {
	SecretMap        map[string]string
	MountOptions     []string
	MounterUtils     utils.MounterUtils
	KnownS3FSOptions *pkgutils.Set
	DefaultParams    map[string]string
	Gid              string
	ReadOnly         bool
}

func NewS3fsMounter(params S3fsMounterParams) Mounter {
	secretMap := params.SecretMap
	mountOptions := params.MountOptions
	mounterUtils := params.MounterUtils
	knownS3FSOptions := params.KnownS3FSOptions
	defaultParams := params.DefaultParams
	klog.Info("-newS3fsMounter-")
	mounter := &S3fsMounter{}
	mounter.MounterUtils = mounterUtils
	if secretMap == nil && mountOptions == nil && knownS3FSOptions == nil && defaultParams == nil { // For unmount request
		return mounter
	}
	var (
		val       string
		check     bool
		accessKey string
		secretKey string
		apiKey    string
	)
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
	if val, check = secretMap[constants.ApiKey]; check {
		apiKey = val
	}
	if val, check = secretMap[constants.KpRootKeyCRN]; check {
		mounter.KpRootKeyCrn = val
	}
	if val, check = secretMap["iamEndpoint"]; check {
		mounter.IAMEndpoint = val
	}
	if apiKey != "" {
		mounter.AccessKeys = fmt.Sprintf(":%s", apiKey)
		mounter.AuthType = "iam"
	} else {
		mounter.AccessKeys = fmt.Sprintf("%s:%s", accessKey, secretKey)
		mounter.AuthType = "hmac"
	}
	kpRootKeyCrnMasked := ""
	if mounter.KpRootKeyCrn != "" {
		kpRootKeyCrnMasked = "xxxxxxx"
	}
	klog.Infof("newS3fsMounter args:\n\tbucketName: [%s]\n\tobjectPath: [%s]\n\tendPoint: [%s]\n\tlocationConstraint: [%s]\n\tauthType: [%s]\n\tkpRootKeyCrn: [%s]",
		mounter.BucketName, mounter.ObjectPath, mounter.EndPoint, mounter.LocConstraint, mounter.AuthType, kpRootKeyCrnMasked)
	updatedOptions, addMountParam := updateS3FSMountOptions(mountOptions, secretMap, knownS3FSOptions, defaultParams, params.Gid, params.ReadOnly)
	mounter.MountOptions = updatedOptions
	mounter.AddMountParam = addMountParam
	return mounter
}

func (s3fs *S3fsMounter) Mount(source string, target string) error {
	klog.Info("-S3FSMounter Mount-")
	klog.Infof("Mount args:\n\tsource: <%s>\n\ttarget: <%s>", source, target)

	var s3fsCredDir string
	if mountWorker {
		s3fsCredDir = constants.MounterConfigPathOnHost
	} else {
		s3fsCredDir = constants.MounterConfigPathOnPodS3fs
	}

	var bucketName string
	var pathExist bool
	var err error

	metaPath := path.Join(s3fsCredDir, fmt.Sprintf("%x", sha256.Sum256([]byte(target))))

	if pathExist, err = checkPath(metaPath); err != nil {
		klog.Errorf("S3FSMounter Mount: Cannot stat directory %s: %v", metaPath, err)
		return fmt.Errorf("S3FSMounter Mount: Cannot stat directory %s: %v", metaPath, err)
	}

	if !pathExist {
		if err = MakeDir(metaPath, 0755); // #nosec G301: used for s3fs
		err != nil {
			klog.Errorf("S3FSMounter Mount: Cannot create directory %s: %v", metaPath, err)
			return fmt.Errorf("S3FSMounter Mount: Cannot create directory %s: %v", metaPath, err)
		}
	}

	passwdFile := path.Join(metaPath, passFile)
	if err = writePassWrap(passwdFile, s3fs.AccessKeys); err != nil {
		klog.Errorf("S3FSMounter Mount: Cannot create file: %v", err)
		return fmt.Errorf("S3FSMounter Mount: Cannot create file: %v", err)
	}

	if s3fs.ObjectPath != "" {
		if strings.HasPrefix(s3fs.ObjectPath, "/") {
			bucketName = fmt.Sprintf("%s:%s", s3fs.BucketName, s3fs.ObjectPath)
		} else {
			bucketName = fmt.Sprintf("%s:/%s", s3fs.BucketName, s3fs.ObjectPath)
		}
	} else {
		bucketName = s3fs.BucketName
	}

	args, wnOp := s3fs.formulateMountOptions(bucketName, target, passwdFile)

	if mountWorker {
		klog.Info(" Mount on Worker started...")

		mountReq := struct {
			Path    string            `json:"path"`
			Bucket  string            `json:"bucket"`
			Mounter string            `json:"mounter"`
			Args    map[string]string `json:"args"`
		}{
			Path:    target,
			Bucket:  bucketName,
			Mounter: constants.S3FS,
			Args:    wnOp,
		}
		payloadBytes, err := json.Marshal(mountReq)
		if err != nil {
			klog.Errorf("Error marshalling mount request: %v", err)
			return err
		}

		klog.Infof("Worker Mounting Payload: path=%s bucket=%s mounter=%s", target, bucketName, constants.S3FS)

		err = mounterRequest(string(payloadBytes), "http://unix/api/cos/mount")
		if err != nil {
			klog.Error("failed to mount on  worker...", err)
			return err
		}
		return nil
	}
	klog.Info("NodeServer Mounting...")
	return s3fs.MounterUtils.FuseMount(target, constants.S3FS, args)
}

func (s3fs *S3fsMounter) Unmount(target string) error {
	klog.Info("-S3FSMounter Unmount-")
	klog.Infof("Unmount args:\n\ttarget: <%s>", target)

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

		removeFile(constants.MounterConfigPathOnHost, target)
		return nil
	}
	klog.Info("NodeServer Unmounting...")

	err := s3fs.MounterUtils.FuseUnmount(target)
	if err != nil {
		return err
	}

	removeFile(constants.MounterConfigPathOnPodS3fs, target)
	return nil
}

// GetKnownS3FSOptions returns a Set of known s3fs mount option names used to
// classify options as known (standard s3fs) or unknown (custom for addMountParam)
func GetKnownS3FSOptions() *pkgutils.Set {
	return pkgutils.NewSetWithValues(
		"allow_other", "auto_cache", "cipher_suites", "compat_dir",
		"connect_timeout", "curldbg", "dbglevel",
		"default_acl", "disable_noobj_cache", "endpoint",
		"gid", "ibm_iam_auth", "ibm_iam_endpoint",
		"instance_name", "kernel_cache", "max_background",
		"max_dirty_data", "max_stat_cache_size", "mp_umask",
		"multipart_size", "multireq_max", "parallel_count",
		"passwd_file", "ro", "readwrite_timeout",
		"retries", "sigv2", "sigv4",
		"stat_cache_expire", "uid", "umask",
		"url", "use_path_request_style", "use_xattr",
		"tmpdir", "use_cache",
	)
}

// classifyMountOptions separates mount options into known and unknown categories by checking against knownOptions Set
func classifyMountOptions(options []string, knownOptions *pkgutils.Set, knownMap, unknownMap map[string]string) {
	for _, opt := range options {
		opt = strings.TrimSpace(opt)
		if opt == "" {
			continue
		}

		opts := strings.SplitN(opt, "=", 2)
		optName := strings.TrimSpace(opts[0])

		if optName == "" {
			if opt != "" {
				klog.Infof("Invalid mount option: %s", opt)
			}
			continue
		}

		var optValue string
		if len(opts) == 2 {
			optValue = strings.TrimSpace(opts[1])
		} else {
			optValue = optName
		}

		if knownOptions.Contains(optName) {
			knownMap[optName] = optValue
		} else {
			unknownMap[optName] = optValue
		}
	}
}

func buildMountOptionsSlice(mountOptsMap, defaultParams map[string]string) []string {
	updatedOptions := make([]string, 0, len(mountOptsMap)+len(defaultParams))

	for key, val := range mountOptsMap {
		if key != val {
			updatedOptions = append(updatedOptions, fmt.Sprintf("%s=%s", key, val))
		} else {
			updatedOptions = append(updatedOptions, val)
		}
	}

	for key, value := range defaultParams {
		if value != "" {
			if _, exists := mountOptsMap[key]; !exists {
				updatedOptions = append(updatedOptions, fmt.Sprintf("%s=%s", key, value))
			}
		}
	}

	return updatedOptions
}

func buildAddMountParam(unknownOptionsMap map[string]string) string {
	if len(unknownOptionsMap) == 0 {
		return ""
	}

	unknownOptionsList := make([]string, 0, len(unknownOptionsMap))
	for optName, optValue := range unknownOptionsMap {
		if optName == optValue {
			unknownOptionsList = append(unknownOptionsList, optName)
		} else {
			unknownOptionsList = append(unknownOptionsList, fmt.Sprintf("%s=%s", optName, optValue))
		}
	}

	return strings.Join(unknownOptionsList, ",")
}

func updateS3FSMountOptions(defaultMountOp []string, secretMap map[string]string, knownS3FSOptions *pkgutils.Set, defaultParams map[string]string, gid string, readOnly bool) ([]string, string) {
	mountOptsMap := make(map[string]string)
	unknownOptionsMap := make(map[string]string)

	// Classify StorageClass's mount options into known (standard s3fs) and unknown (custom) categories
	classifyMountOptions(defaultMountOp, knownS3FSOptions, mountOptsMap, unknownOptionsMap)

	if stringData, ok := secretMap["mountOptions"]; ok {
		lines := strings.Split(stringData, "\n")
		// Classify secret's mount options into known (standard s3fs) and unknown (custom) categories
		classifyMountOptions(lines, knownS3FSOptions, mountOptsMap, unknownOptionsMap)
	} else {
		klog.Infof("No new mountOptions found. Using default mountOptions from storageclass: %v", mountOptsMap)
	}

	// If cipher_suites is set to "default", drop it — "default" is not a valid s3fs/libcurl cipher
	// suite value and causes mount failures (curlCode 59). Users migrating from cos-flex may have
	// "cipher_suites=default" in their CSI secret mountOptions; silently ignoring it lets s3fs use
	// its own built-in cipher defaults.
	if strings.EqualFold(mountOptsMap[constants.CipherSuitesKey], "default") {
		klog.Infof("Skipping cipher_suites=default: 'default' is not a valid s3fs cipher suite value")
		delete(mountOptsMap, constants.CipherSuitesKey)
	}

	// To mount the bucket in read-only mode using s3fs based on PVC accessMode "ReadOnlyMany"
	if readOnly {
		mountOptsMap["ro"] = "true"
	}

	// set uid and gid params, if present in csi secret "data" section
	if secretMap["uid"] != "" {
		mountOptsMap["uid"] = secretMap["uid"]
	}

	if secretMap["gid"] != "" {
		mountOptsMap["gid"] = secretMap["gid"]
	}

	if gid != "" { // override gid, based on fsGroup defined in securityContext of the workload pod, if defined
		mountOptsMap["gid"] = gid
	}

	if mountOptsMap["gid"] != "" && mountOptsMap["uid"] == "" {
		mountOptsMap["uid"] = mountOptsMap["gid"]
	}

	// retaining explicit handling for following 2 options for backward compatibility
	if val, check := secretMap["tmpdir"]; check {
		mountOptsMap["tmpdir"] = val
	}
	if val, check := secretMap["use_cache"]; check {
		mountOptsMap["use_cache"] = val
	}

	updatedOptions := buildMountOptionsSlice(mountOptsMap, defaultParams)
	addMountParam := buildAddMountParam(unknownOptionsMap)

	klog.Infof("updated S3fsMounter Options: %v", updatedOptions)
	if addMountParam != "" {
		klog.Infof("addMountParam (unknown options): %s", addMountParam)
	}
	return updatedOptions, addMountParam
}

func (s3fs *S3fsMounter) formulateMountOptions(bucket, target, passwdFile string) (nodeServerOp []string, workerNodeOp map[string]string) {
	nodeServerOp = []string{
		bucket,
		target,
		"-o", "use_path_request_style",
		"-o", fmt.Sprintf("passwd_file=%s", passwdFile),
		"-o", fmt.Sprintf("url=%s", s3fs.EndPoint),
		"-o", "allow_other",
		"-o", "mp_umask=002",
		"-o", fmt.Sprintf("instance_name=%s", target),
	}

	workerNodeOp = map[string]string{
		"use_path_request_style": "true",
		"passwd_file":            passwdFile,
		"url":                    s3fs.EndPoint,
		"allow_other":            "true",
		"mp_umask":               "002",
		"instance_name":          target,
	}

	if s3fs.LocConstraint != "" {
		nodeServerOp = append(nodeServerOp, "-o", fmt.Sprintf("endpoint=%s", s3fs.LocConstraint))
		workerNodeOp["endpoint"] = s3fs.LocConstraint
	}

	for _, val := range s3fs.MountOptions {
		nodeServerOp = append(nodeServerOp, "-o")
		nodeServerOp = append(nodeServerOp, val)

		splitVal := strings.Split(val, "=")
		if len(splitVal) == 1 {
			workerNodeOp[splitVal[0]] = "true"
		} else {
			workerNodeOp[splitVal[0]] = splitVal[1]
		}
	}

	if s3fs.AuthType != "hmac" {
		nodeServerOp = append(nodeServerOp, "-o", "ibm_iam_auth")
		nodeServerOp = append(nodeServerOp, "-o", "ibm_iam_endpoint="+s3fs.IAMEndpoint)

		workerNodeOp["ibm_iam_auth"] = "true"
		workerNodeOp["ibm_iam_endpoint"] = s3fs.IAMEndpoint
	} else {
		nodeServerOp = append(nodeServerOp, "-o", "default_acl=private")
		workerNodeOp["default_acl"] = "private"
	}

	// object-path mounts a sub-directory of the bucket, so directories created
	// without a directory-marker object are not visible unless compat_dir is set.
	// Add it by default unless the user already provided it via mount options.
	if _, set := workerNodeOp[compatDirOpt]; s3fs.ObjectPath != "" && !set {
		nodeServerOp = append(nodeServerOp, "-o", compatDirOpt)
		workerNodeOp[compatDirOpt] = "true"
	}

	// Add unknown mount options to workerNodeOp for mounter service
	if s3fs.AddMountParam != "" {
		workerNodeOp["add-mount-param"] = s3fs.AddMountParam
		klog.Infof("Adding unknown mount options to mounter request: %s", s3fs.AddMountParam)
	}

	return
}

func removeS3FSCredFile(credDir, target string) {
	metaPath := path.Join(credDir, fmt.Sprintf("%x", sha256.Sum256([]byte(target))))

	for retry := 1; retry <= maxRetries; retry++ {
		_, err := Stat(metaPath)
		if err != nil {
			if os.IsNotExist(err) {
				klog.Infof("removeS3FSCredFile: Password file directory does not exist: %s", metaPath)
				return
			}
			klog.Errorf("removeS3FSCredFile: Attempt %d - Failed to stat path %s: %v", retry, metaPath, err)
			time.Sleep(constants.Interval)
			continue
		}
		err = RemoveAll(metaPath)
		if err != nil {
			klog.Errorf("removeS3FSCredFile: Attempt %d - Failed to remove password file path %s: %v", retry, metaPath, err)
			time.Sleep(constants.Interval)
			continue
		}
		klog.Infof("removeS3FSCredFile: Successfully removed password file path: %s", metaPath)
		return
	}
	klog.Errorf("removeS3FSCredFile: Failed to remove password file after %d attempts", maxRetries)
}
