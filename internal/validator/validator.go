// Package validator validates handler inputs and converts failures into
// apperror.CodeInvalidArgument errors.
package validator

import (
	"github.com/kurnhyalcantara/kingler/pkg/apperror"
	_validator "github.com/kurnhyalcantara/kingler/pkg/platform/validator"

	"github.com/kurnhyalcantara/temtem/internal/delivery/dto"
	"github.com/kurnhyalcantara/temtem/internal/domain"
)

type Validator struct {
	v *_validator.Validator
}

func New(v *_validator.Validator) *Validator {
	return &Validator{v: v}
}

func (val *Validator) CreateExample(in dto.CreateExampleInput) error { return val.check(in) }
func (val *Validator) GetExample(in dto.GetExampleInput) error       { return val.check(in) }
func (val *Validator) ListExamples(in dto.ListExamplesInput) error   { return val.check(in) }
func (val *Validator) UpdateExample(in dto.UpdateExampleInput) error { return val.check(in) }
func (val *Validator) DeleteExample(in dto.DeleteExampleInput) error { return val.check(in) }

func (val *Validator) check(in any) error {
	if err := val.v.Struct(in); err != nil {
		return apperror.Invalid(err.Error()).WithBiz(domain.ErrCodeBadRequest, domain.ClientBack)
	}
	return nil
}
