package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ImageSyncResourceModel struct {
	Source                           types.String `tfsdk:"source"`
	Destination                      types.String `tfsdk:"destination"`
	SourceDigest                     types.String `tfsdk:"source_digest"`
	UseApplicationDefaultCredentials types.Bool   `tfsdk:"use_application_default_credentials"`
	KmsKeyId                         types.String `tfsdk:"kms_key_id"`
	Id                               types.String `tfsdk:"id"`
}
