package statics

import "embed"

// EmailTemplates embeds HTML email templates from statics/email_templates.
//
//go:embed email_templates/*.html
var EmailTemplates embed.FS
