// Package linkerd - Error codes for the adapter
package linkerd

import (
	"github.com/layer5io/meshkit/errors"
)

var (
	// ErrInstallLinkerdCode is the error code for ErrInstallLinkerd
	ErrInstallLinkerdCode = "1003"
	// ErrMeshConfigCode is the error code for ErrMeshConfig
	ErrMeshConfigCode = "1004"
	// ErrFetchManifestCode is the error code for ErrFetchManifest
	ErrFetchManifestCode = "1005"
	// ErrDownloadBinaryCode is the error code for ErrDownloadBinary
	ErrDownloadBinaryCode = "1006"
	// ErrInstallBinaryCode is the error code for ErrInstallBinary
	ErrInstallBinaryCode = "1007"
	// ErrClientConfigCode is the error code for ErrClientConfig
	ErrClientConfigCode = "1008"
	// ErrClientSetCode is the error code for ErrClientSet
	ErrClientSetCode = "1009"
	// ErrSampleAppCode is the error code for ErrSampleApp
	ErrSampleAppCode = "1011"
	// ErrCustomOperationCode is the error code for ErrCustomOperation
	ErrCustomOperationCode = "1012"
	// ErrOpInvalidCode is the error code for ErrOpInvalid
	ErrOpInvalidCode = "1013"
	// ErrInvalidOAMComponentTypeCode represents the error code which is
	// generated when an invalid oam component is requested
	ErrInvalidOAMComponentTypeCode = "1014"
	// ErrLinkerdCoreComponentFailCode represents the error code which is
	// generated when an linkerd core operations fails
	ErrLinkerdCoreComponentFailCode = "1015"
	// ErrProcessOAMCode represents the error code which is
	// generated when an OAM operations fails
	ErrProcessOAMCode = "1016"
	// ErrParseLinkerdCoreComponentCode represents the error code which is
	// generated when linkerd core component manifest parsing fails
	ErrParseLinkerdCoreComponentCode = "1017"
	// ErrParseOAMComponentCode represents the error code which is
	// generated during the OAM component parsing
	ErrParseOAMComponentCode = "1018"
	// ErrParseOAMConfigCode represents the error code which is
	// generated during the OAM configuration parsing
	ErrParseOAMConfigCode = "1019"

	// ErrApplyHelmChartCode represents the error code which is
	// generated during the Helm Chart installation
	ErrApplyHelmChartCode = "1020"

	// ErrNilClientCode represents the error code which is
	// generated when Kubernetes client is nil
	ErrNilClientCode = "1021"

	// ErrAddonFromHelmCode represents the error while installing addons through helm charts
	ErrAddonFromHelmCode = "1022"

	// ErrFetchLinkerdVersionsCode represents the error code which is
	// generated when linkerd version fetching fails
	ErrFetchLinkerdVersionsCode = "1033"

	// ErrInvalidVersionForMeshInstallationCode represents the error while installing mesh through helm charts with invalid version
	ErrInvalidVersionForMeshInstallationCode = "1023"

	// ErrAnnotatingNamespaceCode represents the error while annotating namespace
	ErrAnnotatingNamespaceCode = "1024"
	// ErrInvalidVersionForMeshInstallation represents the error while installing mesh through helm charts with invalid version
	ErrInvalidVersionForMeshInstallation = errors.New(ErrInvalidVersionForMeshInstallationCode, errors.Alert, []string{"Invalid version passed for helm based installation"}, []string{"Version passed is invalid"}, []string{"Version might not be prefixed with \"stable-\" or \"edge-\""}, []string{"Version should be prefixed with \"stable-\" or \"edge-\"", "Version might be empty"})
	// ErrFetchLinkerdVersions represents the error while fetching linkerd versions
	ErrFetchLinkerdVersions = errors.New(ErrFetchLinkerdVersionsCode, errors.Alert, []string{"could not get any linkerd versions"}, []string{"versions for linkerd could not be fetched"}, []string{"could not reach github.com/linkerd/linkerd2", "no versions could be fetched from linkerd release page"}, []string{"make sure adapter is reachable to github"})
	// ErrOpInvalid is the error for invalid operation
	ErrOpInvalid = errors.New(ErrOpInvalidCode, errors.Alert, []string{"Invalid operation"}, []string{"The requested operation is not supported by the Linkerd adapter"}, []string{"The operation name sent by Meshery Server does not match any operation supported by this adapter"}, []string{"Retry with a supported Linkerd operation", "Make sure Meshery Server and the Linkerd adapter versions are compatible"})

	// ErrParseOAMComponent represents the error which is
	// generated during the OAM component parsing
	ErrParseOAMComponent = errors.New(ErrParseOAMComponentCode, errors.Alert, []string{"error parsing the component"}, []string{"Error occurred while parsing application component in the OAM request made by Meshery server"}, []string{"Could not unmarshall configuration component received via ProcessOAM gRPC call into a valid Component struct"}, []string{"Check if Meshery Server is creating valid component for ProcessOAM gRPC call. This error should never happen and can be reported as a bug in Meshery Server. Also check if Meshery Server and adapters are referring to same component struct provided in MeshKit."})

	// ErrParseOAMConfig represents the error which is
	// generated during the OAM configuration parsing
	ErrParseOAMConfig = errors.New(ErrParseOAMConfigCode, errors.Alert, []string{"error parsing the configuration"}, []string{"Error occurred while parsing configuration in the request made by Meshery Server"}, []string{"Could not unmarshall OAM config received via ProcessOAM gRPC call into a valid Config struct"}, []string{"Check if Meshery Server is creating valid config for ProcessOAM gRPC call. This error should never happen and can be reported as a bug in Meshery Server. Also, confirm that Meshery Server and Adapters are referring to same config struct provided in MeshKit"})

	// ErrNilClient represents the error which is
	// generated when Kubernetes client is nil
	ErrNilClient = errors.New(ErrNilClientCode, errors.Alert, []string{"Kubernetes client not initialized"}, []string{"Kubernetes client is nil"}, []string{"Kubernetes client not initialized"}, []string{"Reconnect the Meshery Adapter to Meshery Server"})
)

// ErrInstallLinkerd is the error for install mesh
func ErrInstallLinkerd(err error) error {
	return errors.New(ErrInstallLinkerdCode, errors.Alert, []string{"Error with Linkerd operation: "}, []string{err.Error()}, []string{"Linkerd may have been installed with the linkerd binary or manifests instead of Helm, so no Helm release exists in the cluster", "The Helm release or chart may not be present in the cluster", "The cluster may not be reachable with the provided kubeconfig"}, []string{"No action is needed if the fallback manifest installation or removal succeeds", "If the operation ultimately fails, verify that the cluster is reachable and check whether Linkerd was installed via Helm, the linkerd binary, or manifests"})
}

// ErrMeshConfig is the error for mesh config
func ErrMeshConfig(err error) error {
	return errors.New(ErrMeshConfigCode, errors.Alert, []string{"Error configuration mesh: "}, []string{err.Error()}, []string{"The mesh specification could not be read from the adapter configuration"}, []string{"Reconnect the Linkerd adapter to Meshery Server so the mesh configuration is refreshed", "Make sure Meshery Server and the Linkerd adapter versions are compatible"})
}

// ErrFetchManifest is the error for mesh port forward
func ErrFetchManifest(err error, des string) error {
	return errors.New(ErrFetchManifestCode, errors.Alert, []string{"Error fetching mesh manifest: %s", des}, []string{err.Error()}, []string{"The linkerd binary could not be found or downloaded", "The requested Linkerd version may not exist"}, []string{"Make sure the adapter can reach github.com to download the linkerd binary", "Verify that the requested Linkerd version exists"})
}

// ErrDownloadBinary is the error while downloading linkerd binary
func ErrDownloadBinary(err error) error {
	return errors.New(ErrDownloadBinaryCode, errors.Alert, []string{"Error downloading Linkerd binary: "}, []string{err.Error()}, []string{"Could not reach github.com to download the Linkerd binary", "The requested Linkerd release may not exist"}, []string{"Check network connectivity from the adapter and verify that the requested Linkerd version exists", "See https://docs.github.com/en/rest/reference/repos#releases for more details"})
}

// ErrInstallBinary is the error while downloading linkerd binary
func ErrInstallBinary(err error) error {
	return errors.New(ErrInstallBinaryCode, errors.Alert, []string{"Error installing Linkerd binary: "}, []string{err.Error()}, []string{"The adapter may not have permission to write the Linkerd binary to disk", "The downloaded Linkerd binary may be incomplete"}, []string{"Make sure the adapter has write access to its configuration directory", "Remove any incomplete cached Linkerd binary from the adapter configuration directory before retrying"})
}

// ErrClientConfig is the error for setting client config
func ErrClientConfig(err error) error {
	return errors.New(ErrClientConfigCode, errors.Alert, []string{"Error setting client config: "}, []string{err.Error()}, []string{"The kubeconfig provided to the adapter may be invalid or incomplete"}, []string{"Reconnect the Linkerd adapter to Meshery Server with a valid kubeconfig"})
}

// ErrClientSet is the error for setting clientset
func ErrClientSet(err error) error {
	return errors.New(ErrClientSetCode, errors.Alert, []string{"Error setting clientset: "}, []string{err.Error()}, []string{"The Kubernetes client could not be created from the provided kubeconfig", "The cluster may not be reachable"}, []string{"Verify that the kubeconfig is valid and the cluster is reachable", "Reconnect the Linkerd adapter to Meshery Server"})
}

// ErrSampleApp is the error for streaming event
func ErrSampleApp(err error) error {
	return errors.New(ErrSampleAppCode, errors.Alert, []string{"Error with sample app operation"}, []string{err.Error(), "Error occurred while trying to install a sample application using manifests"}, []string{"Invalid kubeclient config", "Invalid manifest"}, []string{"Reconnect your adapter to meshery server to refresh the kubeclient"})
}

// ErrCustomOperation is the error for streaming event
func ErrCustomOperation(err error) error {
	return errors.New(ErrCustomOperationCode, errors.Alert, []string{"Error with custom operation"}, []string{"Error occurred while applying custom manifest to the cluster", err.Error()}, []string{"Invalid kubeclient config", "Invalid manifest"}, []string{"Make sure to apply a valid Kubernetes manifest"})
}

// ErrParseLinkerdCoreComponent is the error when linkerd core component manifest parsing fails
func ErrParseLinkerdCoreComponent(err error) error {
	return errors.New(ErrParseLinkerdCoreComponentCode, errors.Alert, []string{"linkerd core component manifest parsing failing"}, []string{err.Error()}, []string{"The Linkerd core component manifest may be malformed or in an unexpected format"}, []string{"Make sure the Linkerd version is supported by this adapter", "Report the issue if it persists with a supported Linkerd version"})
}

// ErrInvalidOAMComponentType is the error when the OAM component name is not valid
func ErrInvalidOAMComponentType(compName string) error {
	return errors.New(ErrInvalidOAMComponentTypeCode, errors.Alert, []string{"invalid OAM component name: ", compName}, []string{"The requested OAM component type is not supported by the Linkerd adapter"}, []string{"Meshery Server sent a component type that this adapter does not handle"}, []string{"Use a Linkerd component type supported by this adapter", "Make sure Meshery Server and the Linkerd adapter versions are compatible"})
}

// ErrLinkerdCoreComponentFail is the error when core linkerd component processing fails
func ErrLinkerdCoreComponentFail(err error) error {
	return errors.New(ErrLinkerdCoreComponentFailCode, errors.Alert, []string{"error in linkerd core component"}, []string{err.Error()}, []string{"The Linkerd core component could not be applied to the cluster", "The cluster may not be reachable with the provided kubeconfig"}, []string{"Verify that the cluster is reachable and the kubeconfig has sufficient permissions", "Check the Linkerd core component configuration and retry"})
}

// ErrProcessOAM is a generic error which is thrown when an OAM operations fails
func ErrProcessOAM(err error) error {
	return errors.New(ErrProcessOAMCode, errors.Alert, []string{"error performing OAM operations"}, []string{err.Error()}, []string{"The OAM request sent by Meshery Server could not be processed by the adapter"}, []string{"Make sure Meshery Server and the Linkerd adapter versions are compatible", "Retry the operation and report the issue if it persists"})
}

// ErrApplyHelmChart is an error which is thrown when apply helm chart fails
func ErrApplyHelmChart(err error) error {
	return errors.New(ErrApplyHelmChartCode, errors.Alert, []string{"error applying helm chart"}, []string{err.Error()}, []string{"Linkerd may have been installed with the linkerd binary or manifests instead of Helm, so no Helm release exists to uninstall", "The Helm chart repository may not be reachable or the requested chart version may not exist", "The cluster may not be reachable with the provided kubeconfig"}, []string{"No action is needed if the fallback manifest installation or removal succeeds", "Verify that the requested Linkerd version is prefixed with stable- or edge- and exists in the Helm chart repository", "Make sure the cluster is reachable and the kubeconfig has sufficient permissions"})
}

// ErrAddonFromHelm is the error for installing addons through helm chart
func ErrAddonFromHelm(err error) error {
	return errors.New(ErrAddonFromHelmCode, errors.Alert, []string{"Error with addon install operation by helm chart"}, []string{err.Error()}, []string{"The helm chart URL in additional properties of addon operation might be incorrect", "Could not apply service patch file for the given addon"}, []string{"Verify the helm chart URL in the additional properties of the addon operation", "Make sure the cluster is reachable and the kubeconfig has sufficient permissions"})
}

// ErrAnnotatingNamespace is the error while annotating the namespace
func ErrAnnotatingNamespace(err error) error {
	return errors.New(ErrAnnotatingNamespaceCode, errors.Alert, []string{"Error with annotating namespace"}, []string{err.Error()}, []string{"Could not get the namespace in cluster", "Could not update namespace in cluster"}, []string{"Make sure the cluster is reachable"})
}
