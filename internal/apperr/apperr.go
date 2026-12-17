package apperr

import (
	"errors"
	"net/http"
)

// Error 是带 HTTP 状态码与消息键的业务错误。
type Error struct {
	Status int
	Code   string
	Key    string
}

func (e *Error) Error() string { return e.Code }

// New 创建业务错误。
func New(status int, code, key string) *Error {
	return &Error{Status: status, Code: code, Key: key}
}

// From 提取业务错误，未知错误返回内部错误。
func From(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return Internal
}

var (
	Unauthorized                   = New(http.StatusUnauthorized, "UNAUTHORIZED", "errors.unauthorized")
	Forbidden                      = New(http.StatusForbidden, "FORBIDDEN", "errors.forbidden")
	NotFound                       = New(http.StatusNotFound, "NOT_FOUND", "errors.not_found")
	InvalidRequest                 = New(http.StatusBadRequest, "INVALID_REQUEST", "errors.invalid_request")
	Internal                       = New(http.StatusInternalServerError, "INTERNAL", "errors.internal")
	InvalidCredentials             = New(http.StatusUnauthorized, "INVALID_CREDENTIALS", "errors.invalid_credentials")
	Disabled                       = New(http.StatusForbidden, "DISABLED", "errors.disabled")
	SetupRequired                  = New(http.StatusConflict, "SETUP_REQUIRED", "errors.setup_required")
	SetupCompleted                 = New(http.StatusConflict, "SETUP_COMPLETED", "errors.setup_completed")
	NotAdmin                       = New(http.StatusForbidden, "NOT_ADMIN", "errors.not_admin")
	SuperAdminForbidden            = New(http.StatusForbidden, "SUPER_ADMIN_FORBIDDEN", "errors.super_admin_forbidden")
	UsernameExists                 = New(http.StatusConflict, "USERNAME_EXISTS", "errors.username_exists")
	UserNotFound                   = New(http.StatusNotFound, "USER_NOT_FOUND", "errors.user_not_found")
	UsernameInvalid                = New(http.StatusBadRequest, "USERNAME_INVALID", "errors.username_invalid")
	UsernameRequired               = New(http.StatusBadRequest, "USERNAME_REQUIRED", "errors.username_required")
	PasswordTooShort               = New(http.StatusBadRequest, "PASSWORD_TOO_SHORT", "errors.password_too_short")
	OldPasswordIncorrect           = New(http.StatusBadRequest, "OLD_PASSWORD_INCORRECT", "errors.old_password_incorrect")
	InvalidRole                    = New(http.StatusBadRequest, "INVALID_ROLE", "errors.invalid_role")
	RateLimited                    = New(http.StatusTooManyRequests, "RATE_LIMITED", "errors.rate_limited")
	CSRF                           = New(http.StatusForbidden, "CSRF", "errors.csrf")
	OwnerCannotBeRemoved           = New(http.StatusBadRequest, "OWNER_CANNOT_BE_REMOVED", "errors.owner_cannot_be_removed")
	OwnerCannotChangeRole          = New(http.StatusBadRequest, "OWNER_CANNOT_CHANGE_ROLE", "errors.owner_cannot_change_role")
	CannotTransferToSelf           = New(http.StatusBadRequest, "CANNOT_TRANSFER_TO_SELF", "errors.cannot_transfer_to_self")
	TargetNotMember                = New(http.StatusBadRequest, "TARGET_NOT_MEMBER", "errors.target_not_member")
	MemberExists                   = New(http.StatusConflict, "MEMBER_EXISTS", "errors.member_exists")
	InviteExists                   = New(http.StatusConflict, "INVITE_EXISTS", "errors.invite_exists")
	OwnerRequired                  = New(http.StatusForbidden, "OWNER_REQUIRED", "errors.owner_required")
	StandaloneOnly                 = New(http.StatusBadRequest, "STANDALONE_ONLY", "errors.standalone_only")
	FnOSOnly                       = New(http.StatusBadRequest, "FNOS_ONLY", "errors.fnos_only")
	NameRequired                   = New(http.StatusBadRequest, "NAME_REQUIRED", "errors.name_required")
	NameTooLong                    = New(http.StatusBadRequest, "NAME_TOO_LONG", "errors.name_too_long")
	DescriptionTooLong             = New(http.StatusBadRequest, "DESCRIPTION_TOO_LONG", "errors.description_too_long")
	AdminCannotDisable             = New(http.StatusBadRequest, "ADMIN_CANNOT_DISABLE", "errors.admin_cannot_disable")
	AdminCannotRename              = New(http.StatusBadRequest, "ADMIN_CANNOT_RENAME", "errors.admin_cannot_rename")
	InviteNotFound                 = New(http.StatusNotFound, "INVITE_NOT_FOUND", "errors.invite_not_found")
	LabelTypeNotFound              = New(http.StatusNotFound, "LABEL_TYPE_NOT_FOUND", "errors.label_type_not_found")
	LabelNotFound                  = New(http.StatusNotFound, "LABEL_NOT_FOUND", "errors.label_not_found")
	LabelIconNotFound              = New(http.StatusNotFound, "LABEL_ICON_NOT_FOUND", "errors.label_icon_not_found")
	LabelTypeNameExists            = New(http.StatusConflict, "LABEL_TYPE_NAME_EXISTS", "errors.label_type_name_exists")
	LabelNameExists                = New(http.StatusConflict, "LABEL_NAME_EXISTS", "errors.label_name_exists")
	LabelNameTooLong               = New(http.StatusBadRequest, "LABEL_NAME_TOO_LONG", "errors.label_name_too_long")
	LabelParentInvalid             = New(http.StatusBadRequest, "LABEL_PARENT_INVALID", "errors.label_parent_invalid")
	LabelCycle                     = New(http.StatusBadRequest, "LABEL_CYCLE", "errors.label_cycle")
	LabelIconTooLarge              = New(http.StatusBadRequest, "LABEL_ICON_TOO_LARGE", "errors.label_icon_too_large")
	LabelIconTypeUnsupported       = New(http.StatusBadRequest, "LABEL_ICON_TYPE_UNSUPPORTED", "errors.label_icon_type_unsupported")
	LabelIconInvalid               = New(http.StatusBadRequest, "LABEL_ICON_INVALID", "errors.label_icon_invalid")
	LabelIconInUse                 = New(http.StatusConflict, "LABEL_ICON_IN_USE", "errors.label_icon_in_use")
	ContainerTypeNotFound          = New(http.StatusNotFound, "CONTAINER_TYPE_NOT_FOUND", "errors.container_type_not_found")
	ContainerNotFound              = New(http.StatusNotFound, "CONTAINER_NOT_FOUND", "errors.container_not_found")
	ContainerIconNotFound          = New(http.StatusNotFound, "CONTAINER_ICON_NOT_FOUND", "errors.container_icon_not_found")
	ContainerTypeNameExists        = New(http.StatusConflict, "CONTAINER_TYPE_NAME_EXISTS", "errors.container_type_name_exists")
	ContainerNameExists            = New(http.StatusConflict, "CONTAINER_NAME_EXISTS", "errors.container_name_exists")
	ContainerTypeInUse             = New(http.StatusConflict, "CONTAINER_TYPE_IN_USE", "errors.container_type_in_use")
	ContainerNameTooLong           = New(http.StatusBadRequest, "CONTAINER_NAME_TOO_LONG", "errors.container_name_too_long")
	ContainerParentInvalid         = New(http.StatusBadRequest, "CONTAINER_PARENT_INVALID", "errors.container_parent_invalid")
	ContainerCycle                 = New(http.StatusBadRequest, "CONTAINER_CYCLE", "errors.container_cycle")
	ContainerIconTooLarge          = New(http.StatusBadRequest, "CONTAINER_ICON_TOO_LARGE", "errors.container_icon_too_large")
	ContainerIconTypeUnsupported   = New(http.StatusBadRequest, "CONTAINER_ICON_TYPE_UNSUPPORTED", "errors.container_icon_type_unsupported")
	ContainerIconInvalid           = New(http.StatusBadRequest, "CONTAINER_ICON_INVALID", "errors.container_icon_invalid")
	ContainerIconInUse             = New(http.StatusConflict, "CONTAINER_ICON_IN_USE", "errors.container_icon_in_use")
	ContainerInUse                 = New(http.StatusConflict, "CONTAINER_IN_USE", "errors.container_in_use")
	ItemClassNotFound              = New(http.StatusNotFound, "ITEM_CLASS_NOT_FOUND", "errors.item_class_not_found")
	ItemNotFound                   = New(http.StatusNotFound, "ITEM_NOT_FOUND", "errors.item_not_found")
	ItemAttachmentNotFound         = New(http.StatusNotFound, "ITEM_ATTACHMENT_NOT_FOUND", "errors.item_attachment_not_found")
	ItemPreviewNotFound            = New(http.StatusNotFound, "ITEM_PREVIEW_NOT_FOUND", "errors.item_preview_not_found")
	ItemClassNameExists            = New(http.StatusConflict, "ITEM_CLASS_NAME_EXISTS", "errors.item_class_name_exists")
	ItemClassDeprecated            = New(http.StatusConflict, "ITEM_CLASS_DEPRECATED", "errors.item_class_deprecated")
	ItemDeprecated                 = New(http.StatusConflict, "ITEM_DEPRECATED", "errors.item_deprecated")
	ItemAttached                   = New(http.StatusConflict, "ITEM_ATTACHED", "errors.item_attached")
	ItemNotAttached                = New(http.StatusBadRequest, "ITEM_NOT_ATTACHED", "errors.item_not_attached")
	ItemHasChildren                = New(http.StatusConflict, "ITEM_HAS_CHILDREN", "errors.item_has_children")
	ItemCycle                      = New(http.StatusBadRequest, "ITEM_CYCLE", "errors.item_cycle")
	ItemParentInvalid              = New(http.StatusBadRequest, "ITEM_PARENT_INVALID", "errors.item_parent_invalid")
	ItemContainerRequired          = New(http.StatusBadRequest, "ITEM_CONTAINER_REQUIRED", "errors.item_container_required")
	ItemQuantityInvalid            = New(http.StatusBadRequest, "ITEM_QUANTITY_INVALID", "errors.item_quantity_invalid")
	ItemStatusInvalid              = New(http.StatusBadRequest, "ITEM_STATUS_INVALID", "errors.item_status_invalid")
	ItemOutboundInvalid            = New(http.StatusBadRequest, "ITEM_OUTBOUND_INVALID", "errors.item_outbound_invalid")
	ItemPreviewTooLarge            = New(http.StatusBadRequest, "ITEM_PREVIEW_TOO_LARGE", "errors.item_preview_too_large")
	ItemPreviewInvalid             = New(http.StatusBadRequest, "ITEM_PREVIEW_INVALID", "errors.item_preview_invalid")
	ItemAttachmentTooLarge         = New(http.StatusBadRequest, "ITEM_ATTACHMENT_TOO_LARGE", "errors.item_attachment_too_large")
	ItemAttachmentInvalid          = New(http.StatusBadRequest, "ITEM_ATTACHMENT_INVALID", "errors.item_attachment_invalid")
	ItemDetailTooLong              = New(http.StatusBadRequest, "ITEM_DETAIL_TOO_LONG", "errors.item_detail_too_long")
	ItemRemarkTooLong              = New(http.StatusBadRequest, "ITEM_REMARK_TOO_LONG", "errors.item_remark_too_long")
	ItemTagInvalid                 = New(http.StatusBadRequest, "ITEM_TAG_INVALID", "errors.item_tag_invalid")
	LabelTemplateNotFound          = New(http.StatusNotFound, "LABEL_TEMPLATE_NOT_FOUND", "errors.label_template_not_found")
	LabelTemplateNameExists        = New(http.StatusConflict, "LABEL_TEMPLATE_NAME_EXISTS", "errors.label_template_name_exists")
	LabelTemplateNameTooLong       = New(http.StatusBadRequest, "LABEL_TEMPLATE_NAME_TOO_LONG", "errors.label_template_name_too_long")
	LabelTemplateInvalid           = New(http.StatusBadRequest, "LABEL_TEMPLATE_INVALID", "errors.label_template_invalid")
	LabelTemplateBgInvalid         = New(http.StatusBadRequest, "LABEL_TEMPLATE_BACKGROUND_INVALID", "errors.label_template_background_invalid")
	LabelTemplateBgDimensions      = New(http.StatusBadRequest, "LABEL_TEMPLATE_BACKGROUND_DIMENSIONS", "errors.label_template_background_dimensions")
	LabelTemplateBgTooLarge        = New(http.StatusBadRequest, "LABEL_TEMPLATE_BACKGROUND_TOO_LARGE", "errors.label_template_background_too_large")
	LabelTemplateBgNotFound        = New(http.StatusNotFound, "LABEL_TEMPLATE_BACKGROUND_NOT_FOUND", "errors.label_template_background_not_found")
	LLMSettingsInvalid             = New(http.StatusBadRequest, "LLM_SETTINGS_INVALID", "errors.llm_settings_invalid")
	LLMNotConfigured               = New(http.StatusBadRequest, "LLM_NOT_CONFIGURED", "errors.llm_not_configured")
	LLMVisionNotSupported          = New(http.StatusBadRequest, "LLM_VISION_NOT_SUPPORTED", "errors.llm_vision_not_supported")
	LLMRequestFailed               = New(http.StatusBadGateway, "LLM_REQUEST_FAILED", "errors.llm_request_failed")
	LLMTimeout                     = New(http.StatusGatewayTimeout, "LLM_TIMEOUT", "errors.llm_timeout")
	LLMResponseInvalid             = New(http.StatusBadGateway, "LLM_RESPONSE_INVALID", "errors.llm_response_invalid")
	SmartItemClassInputInvalid     = New(http.StatusBadRequest, "SMART_ITEM_CLASS_INPUT_INVALID", "errors.smart_item_class_input_invalid")
	SmartItemClassImageTooLarge    = New(http.StatusBadRequest, "SMART_ITEM_CLASS_IMAGE_TOO_LARGE", "errors.smart_item_class_image_too_large")
	SmartItemClassImageTypeInvalid = New(http.StatusBadRequest, "SMART_ITEM_CLASS_IMAGE_TYPE_UNSUPPORTED", "errors.smart_item_class_image_type_unsupported")
	SmartItemClassImageDimensions  = New(http.StatusBadRequest, "SMART_ITEM_CLASS_IMAGE_DIMENSIONS", "errors.smart_item_class_image_dimensions")
	SmartItemClassImageTooMany     = New(http.StatusBadRequest, "SMART_ITEM_CLASS_IMAGE_TOO_MANY", "errors.smart_item_class_image_too_many")
	SmartItemClassTextTooLong      = New(http.StatusBadRequest, "SMART_ITEM_CLASS_TEXT_TOO_LONG", "errors.smart_item_class_text_too_long")
	SmartItemClassImageTooManyFrames = New(http.StatusBadRequest, "SMART_ITEM_CLASS_IMAGE_TOO_MANY_FRAMES", "errors.smart_item_class_image_too_many_frames")
	SmartItemClassLongImageRequiresTask = New(http.StatusBadRequest, "SMART_ITEM_CLASS_LONG_IMAGE_REQUIRES_TASK", "errors.smart_item_class_long_image_requires_task")
	SmartItemClassTaskNotFound     = New(http.StatusNotFound, "SMART_ITEM_CLASS_TASK_NOT_FOUND", "errors.smart_item_class_task_not_found")
	SmartItemClassTaskTooMany      = New(http.StatusTooManyRequests, "SMART_ITEM_CLASS_TASK_TOO_MANY", "errors.smart_item_class_task_too_many")
	SmartItemClassContextTooSmall  = New(http.StatusBadRequest, "SMART_ITEM_CLASS_CONTEXT_TOO_SMALL", "errors.smart_item_class_context_too_small")
)
