package v1alpha1

import (
	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ConditionTypeRegistered agentstoragev1.ConditionType = "Registered"

	ReasonRegistering         = "Registering"
	ReasonWaitingForDiscovery = "WaitingForDiscovery"
	ReasonBMCMACTaken         = "BMCMACTaken"
	ReasonCredentialsMissing  = "CredentialsMissing"
	ReasonCredentialsInvalid  = "CredentialsInvalid"
	ReasonTooManyLabels       = "TooManyLabels"
	ReasonNICoRejected        = "NICoRejected"
	ReasonNICoUnreachable     = "NICoUnreachable"
	ReasonSiteMissing         = "SiteMissing"
	ReasonHeld                = "Held"
	ReasonReleased            = "Released"

	ExpectedMachineFinalizer = "nico.vcluster.com/expected-machine"

	ExpectedMachineAnnotation = "nico.vcluster.com/expected-machine"

	MaxExpectedMachineLabels = 10
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:path=nicoexpectedmachines,singular=nicoexpectedmachine
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="BMC MAC",type="string",JSONPath=".spec.bmc.macAddress"
// +kubebuilder:printcolumn:name="Registered",type="string",JSONPath=`.status.conditions[?(@.type=="Registered")].status`
// +kubebuilder:printcolumn:name="Machine",type="string",JSONPath=".status.machineId"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.status) || !has(oldSelf.status.expectedMachineId) || oldSelf.status.expectedMachineId == '' || ((has(self.spec.bmc.address) ? self.spec.bmc.address : '') == (has(oldSelf.spec.bmc.address) ? oldSelf.spec.bmc.address : '') && (has(self.spec.bmc.credentialsName) ? self.spec.bmc.credentialsName : '') == (has(oldSelf.spec.bmc.credentialsName) ? oldSelf.spec.bmc.credentialsName : ''))",message="bmc.address and bmc.credentialsName are locked once the server is registered; delete and re-add the server to change them"

// NICoExpectedMachine registers a NICo server.
// +k8s:openapi-gen=true
type NICoExpectedMachine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:Required
	Spec NICoExpectedMachineSpec `json:"spec,omitempty"`

	// +optional
	Status NICoExpectedMachineStatus `json:"status,omitempty"`
}

func (in *NICoExpectedMachine) GetConditions() agentstoragev1.Conditions {
	return in.Status.Conditions
}

func (in *NICoExpectedMachine) SetConditions(conditions agentstoragev1.Conditions) {
	in.Status.Conditions = conditions
}

// NICoExpectedMachineSpec describes the server.
type NICoExpectedMachineSpec struct {
	// BMC is the host BMC.
	BMC NICoExpectedMachineBMC `json:"bmc"`

	// ChassisSerialNumber is the chassis serial.
	// +kubebuilder:validation:MinLength=1
	ChassisSerialNumber string `json:"chassisSerialNumber"`

	// DPUSerialNumbers lists the DPU serials.
	// +optional
	// +kubebuilder:validation:items:MinLength=1
	DPUSerialNumbers []string `json:"dpuSerialNumbers,omitempty"`

	// DPFEnabled overrides NICo's DPF default.
	// +optional
	DPFEnabled *bool `json:"dpfEnabled,omitempty"`

	// Interfaces NICo should expect.
	// +optional
	Interfaces []NICoExpectedMachineInterface `json:"interfaces,omitempty"`
}

// NICoExpectedMachineBMC describes the host BMC.
type NICoExpectedMachineBMC struct {
	// MACAddress identifies the server; immutable.
	// +kubebuilder:validation:Pattern=`^(([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}|([0-9A-Fa-f]{2}-){5}[0-9A-Fa-f]{2}|[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4})$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="macAddress is immutable"
	MACAddress string `json:"macAddress"`

	// Address pins the BMC IP.
	// +optional
	Address string `json:"address,omitempty"`

	// CredentialsName names the login Secret.
	// +kubebuilder:validation:MinLength=1
	CredentialsName string `json:"credentialsName"`

	// RetainCredentials stops BMC password rotation.
	// +optional
	RetainCredentials bool `json:"retainCredentials,omitempty"`
}

// NICoExpectedMachineInterface is an expected interface.
type NICoExpectedMachineInterface struct {
	// MACAddress is the interface MAC.
	// +kubebuilder:validation:Pattern=`^(([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}|([0-9A-Fa-f]{2}-){5}[0-9A-Fa-f]{2}|[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4})$`
	MACAddress string `json:"macAddress"`

	// Role is the NICo role.
	// +kubebuilder:validation:Enum=Host;HostBmc;DpuBmc;DpuOs
	Role string `json:"role"`

	// NetworkSegmentType is the segment type.
	// +optional
	NetworkSegmentType string `json:"networkSegmentType,omitempty"`

	// FixedIP pins the interface address.
	// +optional
	FixedIP string `json:"fixedIp,omitempty"`

	// FixedMask is the FixedIP netmask.
	// +optional
	FixedMask string `json:"fixedMask,omitempty"`

	// Primary marks the boot interface.
	// +optional
	Primary bool `json:"primary,omitempty"`
}

// NICoExpectedMachineStatus links NICo records.
type NICoExpectedMachineStatus struct {
	// ExpectedMachineID is NICo's expected machine.
	// +optional
	ExpectedMachineID string `json:"expectedMachineId,omitempty"`

	// MachineID is NICo's machine.
	// +optional
	MachineID string `json:"machineId,omitempty"`

	// LabelKeys lists labels sent.
	// +optional
	LabelKeys []string `json:"labelKeys,omitempty"`

	// Conditions report the registration.
	// +optional
	Conditions agentstoragev1.Conditions `json:"conditions,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// NICoExpectedMachineList lists NICoExpectedMachine objects.
type NICoExpectedMachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NICoExpectedMachine `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NICoExpectedMachine{}, &NICoExpectedMachineList{})
}
