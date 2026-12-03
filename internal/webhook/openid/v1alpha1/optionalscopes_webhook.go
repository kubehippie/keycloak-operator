/*
Copyright 2026 Thomas Boerger <thomas@webhippie.de>.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"context"
	"strings"

	openidv1alpha1 "github.com/kubehippie/keycloak-operator/api/openid/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// nolint:unused
// log is for logging in this package.
var optionalscopeslog = logf.Log.WithName("optionalscopes-resource")

// SetupOptionalScopesWebhookWithManager registers the webhook for OptionalScopes in the manager.
func SetupOptionalScopesWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &openidv1alpha1.OptionalScopes{}).
		WithValidator(&OptionalScopesCustomValidator{}).
		WithDefaulter(&OptionalScopesCustomDefaulter{}).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-openid-keycloak-operator-webhippie-de-v1alpha1-optionalscopes,mutating=true,failurePolicy=fail,sideEffects=None,groups=openid.keycloak-operator.webhippie.de,resources=optionalscopes,verbs=create;update,versions=v1alpha1,name=moptionalscopes-v1alpha1.kb.io,admissionReviewVersions=v1

type OptionalScopesCustomDefaulter struct{}

var _ admission.Defaulter[*openidv1alpha1.OptionalScopes] = &OptionalScopesCustomDefaulter{}

func (d *OptionalScopesCustomDefaulter) Default(_ context.Context, optionalScopes *openidv1alpha1.OptionalScopes) error {
	optionalscopeslog.Info("Defaulting for OptionalScopes", "name", optionalScopes.GetName())
	return nil
}

// +kubebuilder:webhook:path=/validate-openid-keycloak-operator-webhippie-de-v1alpha1-optionalscopes,mutating=false,failurePolicy=fail,sideEffects=None,groups=openid.keycloak-operator.webhippie.de,resources=optionalscopes,verbs=create;update,versions=v1alpha1,name=voptionalscopes-v1alpha1.kb.io,admissionReviewVersions=v1

type OptionalScopesCustomValidator struct{}

var _ admission.Validator[*openidv1alpha1.OptionalScopes] = &OptionalScopesCustomValidator{}

func (v *OptionalScopesCustomValidator) ValidateCreate(_ context.Context, optionalScopes *openidv1alpha1.OptionalScopes) (admission.Warnings, error) {
	optionalscopeslog.Info("Validation for OptionalScopes upon creation", "name", optionalScopes.GetName())

	if errs := validateOptionalScopes(optionalScopes); len(errs) > 0 {
		return nil, errs.ToAggregate()
	}

	return nil, nil
}

func (v *OptionalScopesCustomValidator) ValidateUpdate(_ context.Context, oldOptionalScopes, optionalScopes *openidv1alpha1.OptionalScopes) (admission.Warnings, error) {
	optionalscopeslog.Info("Validation for OptionalScopes upon update", "name", optionalScopes.GetName())

	var allErrs field.ErrorList
	allErrs = append(allErrs, validateOptionalScopes(optionalScopes)...)

	if !clientRefEqual(oldOptionalScopes.Spec.ClientRef, optionalScopes.Spec.ClientRef) {
		allErrs = append(allErrs, field.Forbidden(
			field.NewPath("spec", "clientRef"),
			"clientRef is immutable and cannot be changed after creation",
		))
	}

	if len(allErrs) > 0 {
		return nil, allErrs.ToAggregate()
	}

	return nil, nil
}

func (v *OptionalScopesCustomValidator) ValidateDelete(_ context.Context, optionalScopes *openidv1alpha1.OptionalScopes) (admission.Warnings, error) {
	optionalscopeslog.Info("Validation for OptionalScopes upon deletion", "name", optionalScopes.GetName())
	return nil, nil
}

func validateOptionalScopes(optionalScopes *openidv1alpha1.OptionalScopes) field.ErrorList {
	var errs field.ErrorList

	errs = append(errs, validateClientRef(optionalScopes.Spec.ClientRef, field.NewPath("spec", "clientRef"))...)

	if len(optionalScopes.Spec.OptionalScopes) == 0 {
		errs = append(errs, field.Required(
			field.NewPath("spec", "optionalScopes"),
			"optionalScopes must contain at least one client scope name",
		))
	}

	for i, scopeName := range optionalScopes.Spec.OptionalScopes {
		if strings.TrimSpace(scopeName) == "" {
			errs = append(errs, field.Required(
				field.NewPath("spec", "optionalScopes").Index(i),
				"optional scope name must not be empty",
			))
		}
	}

	return errs
}
