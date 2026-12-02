package specs

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	olmv1 "github.com/operator-framework/operator-controller/api/v1"
)

func TestCheckMissingPackageStatus(t *testing.T) {
	const missingPackage = `package "nginxfake" not found in any eligible catalog`
	tests := []struct {
		name            string
		message         string
		installedStatus metav1.ConditionStatus
		wantError       bool
	}{
		{
			name:            "package absent",
			message:         missingPackage,
			installedStatus: metav1.ConditionFalse,
		},
		{
			name:            "catalog API error",
			message:         `error getting package "nginxfake" from catalog "clustercatalog-75501": service unavailable`,
			installedStatus: metav1.ConditionFalse,
			wantError:       true,
		},
		{
			name:            "different package absent",
			message:         `package "other-package" not found in any eligible catalog`,
			installedStatus: metav1.ConditionFalse,
			wantError:       true,
		},
		{
			name:            "unexpected installation",
			message:         missingPackage,
			installedStatus: metav1.ConditionTrue,
			wantError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions := []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: tt.message,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: tt.installedStatus},
			}
			if err := checkMissingPackageStatus(conditions, "nginxfake"); (err != nil) != tt.wantError {
				t.Errorf("checkMissingPackageStatus returned %v, want error: %t", err, tt.wantError)
			}
		})
	}
}
