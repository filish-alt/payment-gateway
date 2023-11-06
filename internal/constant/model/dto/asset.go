package dto

import (
	"mime/multipart"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type UploadAssetRequest struct {
	Asset *multipart.FileHeader `form:"asset" json:"asset"`
	Type  string                `form:"type" json:"type"`
	Name  string                `form:"name" json:"name"`
}

func (u UploadAssetRequest) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Type, validation.Required.Error("type is required")),
		validation.Field(&u.Asset, validation.Required.Error("asset is required")),
		validation.Field(&u.Name,
			validation.Length(1, 64).Error("name can not be more than 64 characters")))
}
