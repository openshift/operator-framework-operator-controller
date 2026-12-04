package specs

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	olmv1 "github.com/operator-framework/operator-controller/api/v1"
)

func TestCheckMissingPackageStatus(t *testing.T) {
	const missingPackage = `package "nginxfake" not found in any eligible catalog`
	tests := []struct {
		name       string
		conditions []metav1.Condition
		wantError  bool
	}{
		{
			name: "package absent",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: missingPackage,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
		},
		{
			name: "catalog API error",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: `error getting package "nginxfake" from catalog "clustercatalog-75501": service unavailable`,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "different package absent",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: `package "other-package" not found in any eligible catalog`,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "package absence message has trailing text",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: missingPackage + "; retry scheduled",
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "unexpected installation",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: missingPackage,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionTrue},
			},
			wantError: true,
		},
		{
			name: "wrong Progressing status",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionFalse,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: missingPackage,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "wrong Progressing reason",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonBlocked,
					Message: missingPackage,
				},
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "Progressing condition absent",
			conditions: []metav1.Condition{
				{Type: olmv1.ClusterExtensionTypeInstalled, Status: metav1.ConditionFalse},
			},
			wantError: true,
		},
		{
			name: "Installed condition absent",
			conditions: []metav1.Condition{
				{
					Type:    olmv1.ClusterExtensionTypeProgressing,
					Status:  metav1.ConditionTrue,
					Reason:  olmv1.ClusterExtensionReasonRetrying,
					Message: missingPackage,
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkMissingPackageStatus(tt.conditions, "nginxfake"); (err != nil) != tt.wantError {
				t.Errorf("checkMissingPackageStatus returned %v, want error: %t", err, tt.wantError)
			}
		})
	}
}
