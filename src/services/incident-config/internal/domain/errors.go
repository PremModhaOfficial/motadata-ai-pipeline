// Package domain contains domain-specific error definitions for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
// [traces-to: US-INC-02.2.01]
// [traces-to: US-INC-02.2.02]
// [traces-to: US-INC-02.2.03]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-02.2.05]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.1.03]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.1.05]
// [traces-to: US-INC-03.1.06]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.02]
// [traces-to: US-INC-03.2.03]
// [traces-to: US-INC-03.2.04]
// [traces-to: US-INC-03.2.05]
// [traces-to: US-INC-03.2.06]
// [traces-to: US-INC-03.2.07]
// [traces-to: US-INC-03.3.01]
// [traces-to: US-INC-03.3.02]
// [traces-to: US-INC-03.3.03]
// [traces-to: US-INC-03.3.04]
// [traces-to: US-INC-03.3.05]
package domain

import (
	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Domain-specific sentinel errors.
var (
	ErrCategoryNotFound       = sdkerrors.New("CATEGORY_NOT_FOUND", "category not found", 404)
	ErrCategoryNameRequired   = sdkerrors.New("CATEGORY_NAME_REQUIRED", "category name is required", 400)
	ErrCategoryNameDuplicate  = sdkerrors.New("CATEGORY_NAME_DUPLICATE", "category name already exists under this parent", 409)
	ErrCategoryCircular       = sdkerrors.New("CATEGORY_CIRCULAR", "circular category reference detected", 400)
	ErrCategoryMaxDepth       = sdkerrors.New("CATEGORY_MAX_DEPTH", "maximum category depth exceeded", 400)
	ErrCategoryHasActiveChild = sdkerrors.New("CATEGORY_HAS_ACTIVE_CHILDREN", "cannot deactivate category with active children", 400)
	ErrCategoryAlreadyActive  = sdkerrors.New("CATEGORY_ALREADY_ACTIVE", "category is already active", 400)
	ErrCategoryInactive       = sdkerrors.New("CATEGORY_INACTIVE", "category is inactive", 400)
	ErrCustomFieldNotFound    = sdkerrors.New("CUSTOM_FIELD_NOT_FOUND", "custom field not found", 404)
	ErrFieldKeyRequired       = sdkerrors.New("FIELD_KEY_REQUIRED", "field key is required", 400)
	ErrFieldLabelRequired     = sdkerrors.New("FIELD_LABEL_REQUIRED", "field label is required", 400)
	ErrFieldKeyDuplicate      = sdkerrors.New("FIELD_KEY_DUPLICATE", "field key already exists", 409)
	ErrFieldImmutable         = sdkerrors.New("FIELD_IMMUTABLE", "field_key and field_type cannot be changed after creation", 400)
	ErrFieldAlreadyActive     = sdkerrors.New("FIELD_ALREADY_ACTIVE", "custom field is already active", 400)
	ErrFieldInactive          = sdkerrors.New("FIELD_INACTIVE", "custom field is inactive", 400)
	ErrInvalidFieldType       = sdkerrors.New("INVALID_FIELD_TYPE", "invalid field type", 400)
	ErrInvalidVisibility      = sdkerrors.New("INVALID_VISIBILITY", "invalid visibility value", 400)
	ErrInvalidFormContext     = sdkerrors.New("INVALID_FORM_CONTEXT", "form context must be 'create' or 'detail'", 400)
	ErrInvalidRegex           = sdkerrors.New("INVALID_REGEX_PATTERN", "regex pattern is invalid", 400)
	ErrValidationFailed       = sdkerrors.New("FIELD_VALIDATION_FAILED", "custom field value validation failed", 400)
	ErrDropdownOptionNotFound = sdkerrors.New("DROPDOWN_OPTION_NOT_FOUND", "dropdown option not found", 404)
	ErrSettingNotFound        = sdkerrors.New("SETTING_NOT_FOUND", "category setting not found", 404)
	ErrInvalidCategoryReq     = sdkerrors.New("INVALID_CATEGORY_REQUIREMENT", "invalid category requirement value", 400)
	ErrOptimisticLockConflict = sdkerrors.New("OPTIMISTIC_LOCK_CONFLICT", "resource was modified by another request", 409)
	ErrNotImplemented         = sdkerrors.New("NOT_IMPLEMENTED", "not implemented", 501)
)
