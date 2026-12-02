/*******************************************************************************
 * IBM Confidential
 * OCO Source Materials
 * IBM Cloud Kubernetes Service, 5737-D43
 * (C) Copyright IBM Corp. 2023 All Rights Reserved.
 * The source code for this program is not published or otherwise divested of
 * its trade secrets, irrespective of what has been deposited with
 * the U.S. Copyright Office.
 ******************************************************************************/

package driver

import (
	"context"
	"fmt"

	"github.com/IBM/ibm-object-csi-driver/pkg/constants"
	"github.com/IBM/ibm-object-csi-driver/pkg/mounter"
	mounterUtils "github.com/IBM/ibm-object-csi-driver/pkg/mounter/utils"
	"github.com/IBM/ibm-object-csi-driver/pkg/utils"
	"github.com/IBM/ibm-object-csi-driver/pkg/validation"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"
)

// Implements Node Server csi.NodeServer
type nodeServer struct {
	*S3Driver
	csi.UnimplementedNodeServer
	Stats utils.StatsUtils
	NodeServerConfig
	Mounter      mounter.NewMounterFactory
	MounterUtils mounterUtils.MounterUtils
}

type NodeServerConfig struct {
	MaxVolumesPerNode int64
	Region            string
	Zone              string
	NodeID            string
	TLSCipherSuite    string
	KnownS3FSOptions  *utils.Set // Set of known (to cos-csi-mounter systemd service) s3fs mount option names used to classify options as known vs unknown
}

func (ns *nodeServer) NodeStageVolume(_ context.Context, req *csi.NodeStageVolumeRequest) (*csi.NodeStageVolumeResponse, error) {
	modifiedRequest, err := utils.ReplaceAndReturnCopy(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Error in modifying requests %v", err))
	}
	klog.V(2).Infof("CSINodeServer-NodeStageVolume: Request %+v", modifiedRequest.(*csi.NodeStageVolumeRequest))

	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	stagingTargetPath := req.GetStagingTargetPath()
	if len(stagingTargetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}

	return &csi.NodeStageVolumeResponse{}, nil
}

func (ns *nodeServer) NodeUnstageVolume(_ context.Context, req *csi.NodeUnstageVolumeRequest) (*csi.NodeUnstageVolumeResponse, error) {
	klog.V(2).Infof("CSINodeServer-NodeUnstageVolume: Request %+v", req)

	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	stagingTargetPath := req.GetStagingTargetPath()
	if len(stagingTargetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}

	return &csi.NodeUnstageVolumeResponse{}, nil
}

func (ns *nodeServer) NodePublishVolume(_ context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	modifiedRequest, err := utils.ReplaceAndReturnCopy(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Error in modifying requests %v", err))
	}
	klog.V(2).Infof("CSINodeServer-NodePublishVolume: Request %v", modifiedRequest.(*csi.NodePublishVolumeRequest))

	volumeMountGroup := req.GetVolumeCapability().GetMount().GetVolumeMountGroup()
	klog.V(2).Infof("CSINodeServer-NodePublishVolume-: volumeMountGroup: %v", volumeMountGroup)

	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	targetPath := req.GetTargetPath()
	if len(targetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}

	if req.GetVolumeCapability() == nil {
		return nil, status.Error(codes.InvalidArgument, "Volume capability missing in request")
	}

	err = ns.Stats.CheckMount(targetPath)
	if err != nil {
		klog.Errorf("Can not validate target mount point: %s %v", targetPath, err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	deviceID := ""
	if req.GetPublishContext() != nil {
		deviceID = req.GetPublishContext()[deviceID]
	}

	readOnly := false
	// Get access mode from volume capability
	// | Kubernetes PVC    | CSI Driver Constant         | readOnly |
	// |-------------------|-----------------------------|----------|
	// | ReadWriteOnce     | SINGLE_NODE_WRITER          | false    |
	// | ReadWriteMany     | MULTI_NODE_MULTI_WRITER     | false    |
	// | ReadOnlyMany      | MULTI_NODE_READER_ONLY      | true     |
	accessMode := req.GetVolumeCapability().GetAccessMode().GetMode()

	if accessMode == csi.VolumeCapability_AccessMode_MULTI_NODE_READER_ONLY {
		readOnly = true
	}
	volumeAttributes := req.GetVolumeContext()
	mountFlags := req.GetVolumeCapability().GetMount().GetMountFlags()
	klog.V(2).Infof("-NodePublishVolume-: targetPath: %v\ndeviceID: %v\nreadonly: %v\nvolumeId: %v\nvolumeAttributes: %v\nmountFlags: %v\n",
		targetPath, deviceID, readOnly, volumeID, volumeAttributes, mountFlags)

	secrets := req.GetSecrets()
	klog.V(2).Infof("-NodePublishVolume-: length of req.GetSecrets() length: %v", len(secrets))
	secretsMasked := make(map[string]string)
	for k, v := range secrets {
		if k == constants.AccessKey || k == constants.SecretKey || k == constants.ApiKey || k == constants.KpRootKeyCRN || k == constants.ServiceId || k == constants.ResourceConfigApiKey {
			secretsMasked[k] = "xxxxxxx"
			continue
		}
		secretsMasked[k] = v
	}
	klog.V(2).Infof("-NodePublishVolume-: secrets: %v", secretsMasked)

	// volumeParams holds the resolved configuration (from PV volumeAttributes, Secret, and driver defaults)
	volumeParams := make(map[string]string)
	for k, v := range secrets {
		volumeParams[k] = v
	}

	cosEndpoint := volumeAttributes["cosEndpoint"]
	if cosEndpoint == "" {
		cosEndpoint = secrets["cosEndpoint"]
	}
	if cosEndpoint == "" {
		return nil, status.Error(codes.InvalidArgument, "S3 Service endpoint not provided")
	}
	volumeParams["cosEndpoint"] = cosEndpoint

	locationConstraint := volumeAttributes["locationConstraint"]
	if locationConstraint == "" {
		locationConstraint = secrets["locationConstraint"]
	}
	if locationConstraint != "" {
		volumeParams["locationConstraint"] = locationConstraint
	}

	iamEndpoint := volumeAttributes["iamEndpoint"]
	if iamEndpoint == "" {
		iamEndpoint = secrets["iamEndpoint"]
	}
	if iamEndpoint == "" {
		iamEndpoint = ns.iamEndpoint
	}
	volumeParams["iamEndpoint"] = iamEndpoint

	bucketName := volumeAttributes["bucketName"]
	if bucketName == "" {
		bucketName = secrets["bucketName"]
	}
	if bucketName == "" {

	// Validate user-provided bucketName or fetch and validate temp bucket from PV.
	if secretMap["bucketName"] != "" {
		if err := validation.ValidateBucketName(secretMap["bucketName"]); err != nil {
			klog.Errorf("Invalid bucketName in secret: %v", err)
			return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid bucketName %q in secret: %v", secretMap["bucketName"], err))
		}
	} else {
		tempBucketName, err := ns.Stats.GetBucketNameFromPV(volumeID)
		if err != nil {
			klog.Errorf("Unable to fetch pv %v", err)
			return nil, status.Error(codes.Internal, err.Error())
		}

		if tempBucketName == "" {
			klog.Errorf("Unable to fetch bucket name from pv")
			return nil, status.Error(codes.Internal, "unable to fetch bucket name from pv")
		}

		if err := validation.ValidateBucketName(tempBucketName); err != nil {
			klog.Errorf("Invalid bucketName from PV: %v", err)
			return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid bucketName %q from PV: %v", tempBucketName, err))
		}

		bucketName = tempBucketName
	}
	volumeParams["bucketName"] = bucketName

	objectPath := volumeAttributes["objectPath"]
	if objectPath == "" {
		objectPath = secrets["objectPath"]
	}
	if objectPath != "" {
		volumeParams["objectPath"] = objectPath
	}

	client := volumeAttributes["client"]
	if client == "" {
		client = secrets["client"]
	}
	if client != "" {
		volumeParams["client"] = client
	}

	mounterType := volumeAttributes["mounter"]
	if mounterType == "" {
		mounterType = secrets["mounter"]
	}
	if mounterType != "" {
		volumeParams["mounter"] = mounterType
	}

	if objectPath := secretMap["objectPath"]; objectPath != "" {
		if err := validation.ValidateObjectPath(objectPath); err != nil {
			klog.Errorf("Invalid objectPath in secret: %v", err)
			return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid objectPath in secret: %v", err))
		}
	}

	var defaultParamsMap = map[string]string{
		constants.CipherSuitesKey: ns.TLSCipherSuite,
	}

	mounterObj := ns.Mounter.NewMounter(mounter.MounterParams{
		Attrib:           volumeAttributes,
		SecretMap:        volumeParams,
		MountFlags:       mountFlags,
		KnownS3FSOptions: ns.KnownS3FSOptions,
		DefaultMOMap:     defaultParamsMap,
		Gid:              volumeMountGroup,
		ReadOnly:         readOnly,
	})

	klog.Info("-NodePublishVolume-: Mount")
	if err = mounterObj.Mount("", targetPath); err != nil {
		klog.Error("-Mount-: failed with error", err)
		return nil, err
	}

	klog.Infof("s3: bucket %s successfully mounted to %s", volumeParams["bucketName"], targetPath)
	return &csi.NodePublishVolumeResponse{}, nil
}

func (ns *nodeServer) NodeUnpublishVolume(_ context.Context, req *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
	klog.V(2).Infof("CSINodeServer-NodeUnpublishVolume: Request: %+v", req)

	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	targetPath := req.GetTargetPath()
	if len(targetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}
	klog.Infof("Unmounting target path %s", targetPath)

	attrib, err := ns.Stats.GetPVAttributes(volumeID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "Failed to get PV details")
	}

	mounterObj := ns.Mounter.NewMounter(mounter.MounterParams{
		Attrib: attrib,
	})

	klog.Info("-NodeUnpublishVolume-: Unmount")
	if err = mounterObj.Unmount(targetPath); err != nil {
		//TODO: Need to handle the case with non existing mount separately - https://github.com/IBM/ibm-object-csi-driver/issues/46
		klog.Infof("UNMOUNT ERROR: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	klog.Infof("Successfully unmounted  target path %s", targetPath)
	return &csi.NodeUnpublishVolumeResponse{}, nil
}

func (ns *nodeServer) NodeGetVolumeStats(_ context.Context, req *csi.NodeGetVolumeStatsRequest) (*csi.NodeGetVolumeStatsResponse, error) {
	klog.V(2).Infof("NodeGetVolumeStats: Request: %+v", req)

	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	volumePath := req.VolumePath
	if volumePath == "" {
		return nil, status.Error(codes.InvalidArgument, "Path Doesn't exist")
	}

	klog.V(2).Info("NodeGetVolumeStats: Start getting Stats")
	//  Making direct call to fs library for the sake of simplicity. That way we don't need to initialize VolumeStatsUtils. If there is a need for VolumeStatsUtils to grow bigger then we can use it
	_, capacity, _, inodes, inodesFree, inodesUsed, err := ns.Stats.FSInfo(volumePath)

	if err != nil {
		data := map[string]string{"VolumeId": volumeID, "Error": err.Error()}
		klog.Error("NodeGetVolumeStats: error occurred while getting volume stats ", data)
		return &csi.NodeGetVolumeStatsResponse{
			VolumeCondition: &csi.VolumeCondition{
				Abnormal: true,
				Message:  err.Error(),
			},
		}, nil
	}

	totalCap, err := ns.Stats.GetTotalCapacityFromPV(volumeID)
	if err != nil {
		return nil, err
	}

	capAsInt64, converted := totalCap.AsInt64()
	if !converted {
		capAsInt64 = capacity
	}
	klog.Info("NodeGetVolumeStats: Total Capacity of Volume: ", capAsInt64)

	capUsed, err := ns.Stats.GetBucketUsage(volumeID)
	if err != nil {
		return nil, err
	}

	// Since `capAvailable` can be negative and K8s will roundoff from int64 to uint64 resulting in misleading value
	// capAvailable := capAsInt64 - capUsed

	resp := &csi.NodeGetVolumeStatsResponse{
		Usage: []*csi.VolumeUsage{
			{
				// Available: capAvailable,
				Total: capAsInt64,
				Used:  capUsed,
				Unit:  csi.VolumeUsage_BYTES,
			},
			{
				Available: inodesFree,
				Total:     inodes,
				Used:      inodesUsed,
				Unit:      csi.VolumeUsage_INODES,
			},
		},
	}

	klog.V(2).Info("NodeGetVolumeStats: Volume Stats ", resp)
	return resp, nil
}

func (ns *nodeServer) NodeExpandVolume(_ context.Context, _ *csi.NodeExpandVolumeRequest) (*csi.NodeExpandVolumeResponse, error) {
	return &csi.NodeExpandVolumeResponse{}, status.Error(codes.Unimplemented, "NodeExpandVolume is not implemented")
}

func (ns *nodeServer) NodeGetCapabilities(_ context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	klog.V(2).Infof("NodeGetCapabilities: Request: %+v", req)
	var caps []*csi.NodeServiceCapability
	for _, cap := range nodeServerCapabilities {
		c := &csi.NodeServiceCapability{
			Type: &csi.NodeServiceCapability_Rpc{
				Rpc: &csi.NodeServiceCapability_RPC{
					Type: cap,
				},
			},
		}
		caps = append(caps, c)
	}
	return &csi.NodeGetCapabilitiesResponse{Capabilities: caps}, nil
}

func (ns *nodeServer) NodeGetInfo(_ context.Context, req *csi.NodeGetInfoRequest) (*csi.NodeGetInfoResponse, error) {
	klog.V(3).Infof("NodeGetInfo: called with args %+v", req)

	topology := &csi.Topology{
		Segments: map[string]string{
			constants.NodeRegionLabel: ns.Region,
			constants.NodeZoneLabel:   ns.Zone,
		},
	}
	resp := &csi.NodeGetInfoResponse{
		NodeId:             ns.NodeID,
		MaxVolumesPerNode:  ns.MaxVolumesPerNode,
		AccessibleTopology: topology,
	}
	klog.V(2).Info("NodeGetInfo: ", resp)
	return resp, nil
}
