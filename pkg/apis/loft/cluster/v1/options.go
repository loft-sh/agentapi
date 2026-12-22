package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +k8s:conversion-gen:explicit-from=net/url.Values
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

type Metal3BMCConsoleOptions struct {
	metav1.TypeMeta `json:",inline"`

	// Method is the BMC console transport: "ssh" or "ipmi" (Serial-over-LAN).
	// Without one, the agent picks the transport that reaches the host serial
	// console: the SSH serial console it finds as for ssh, else Serial-over-LAN
	// unless Redfish reports it as disabled. It never opens the BMC CLI, and
	// takes no port or encryption.
	Method string `json:"method,omitempty"`

	// Target is what an ssh session opens: "serial" (the default) for the host
	// serial console, or "cli" for the BMC's own command-line interface. For the
	// serial console, the agent reads the system's SerialConsole over Redfish: it
	// dials a dedicated console port, or types the entry command into the BMC CLI.
	// Without one, it types the default of the BMC's vendor, and failing that
	// opens the BMC CLI. ipmi always opens the serial console.
	// +optional
	Target string `json:"target,omitempty"`

	// Port on the BMC. Defaults to 623 for ipmi. For ssh it defaults to 22, or to
	// the port of the serial console Redfish reports; a port that is set wins.
	// +optional
	Port int `json:"port,omitempty"`

	// Encryption activates the IPMI Serial-over-LAN payload with encryption and
	// authentication, negotiating an AES cipher suite. Only valid for ipmi.
	// +optional
	Encryption bool `json:"encryption,omitempty"`

	// ConsoleOnly opens the host serial console and nothing whose keys can lead to
	// the BMC CLI: the SSH console port Redfish reports as not shared with the CLI,
	// or else IPMI Serial-over-LAN, where the agent is the SOL client. The agent
	// picks the transport, so method, target, port and encryption must be empty. A
	// BMC with neither is refused. The platform sets it for every session a
	// platform admin did not open.
	// +optional
	ConsoleOnly bool `json:"consoleOnly,omitempty"`
}

func InstallOptions(scheme *runtime.Scheme) error {
	return addKnownOptionsTypes(scheme)
}

func addKnownOptionsTypes(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(
		SchemeGroupVersion,
		&Metal3BMCConsoleOptions{},
	)
	return nil
}
