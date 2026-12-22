package v1alpha1

import (
	"testing"

	agentstoragev1 "github.com/loft-sh/agentapi/v5/pkg/apis/loft/storage/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestAddToSchemeRegistersNICoExpectedMachine(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}

	for kind, obj := range map[string]runtime.Object{
		"NICoExpectedMachine":     &NICoExpectedMachine{},
		"NICoExpectedMachineList": &NICoExpectedMachineList{},
	} {
		gvks, _, err := scheme.ObjectKinds(obj)
		if err != nil {
			t.Fatalf("ObjectKinds(%s): %v", kind, err)
		}
		if len(gvks) != 1 || gvks[0] != SchemeGroupVersion.WithKind(kind) {
			t.Errorf("%s registered as %v, want %v", kind, gvks, SchemeGroupVersion.WithKind(kind))
		}
	}
	if SchemeGroupVersion.String() != "nico.vcluster.com/v1alpha1" {
		t.Errorf("group version = %s, want nico.vcluster.com/v1alpha1", SchemeGroupVersion)
	}
}

func TestNICoExpectedMachineConditions(t *testing.T) {
	machine := &NICoExpectedMachine{}
	machine.SetConditions(agentstoragev1.Conditions{{Type: ConditionTypeRegistered, Status: corev1.ConditionFalse, Reason: ReasonBMCMACTaken}})

	copied := machine.DeepCopy()
	copied.GetConditions()[0].Reason = ReasonHeld

	if got := machine.GetConditions(); len(got) != 1 || got[0].Type != ConditionTypeRegistered || got[0].Reason != ReasonBMCMACTaken {
		t.Errorf("conditions = %v, want one Registered condition with reason %s", got, ReasonBMCMACTaken)
	}
}
