// SPDX-License-Identifier: EUPL-1.2

package pmlp

import (
	"azugo.io/core/config"
	"azugo.io/core/validation"
	"github.com/spf13/viper"
)

type Configuration struct {
	URL                 string `mapstructure:"url" validate:"required,url"`
	Certificate         string `mapstructure:"certifcate" validate:"required"`
	CertificatePassword string `mapstructure:"certifcate_password" validate:"required"`
	SkipVerify          bool   `mapstructure:"skip_verify"`
}

func (c *Configuration) Bind(prefix string, v *viper.Viper) {
	cert, _ := config.LoadRemoteSecret("PMLP_CERTIFICATE")
	psw, _ := config.LoadRemoteSecret("PMLP_CERTIFICATE_PASSWORD")

	v.SetDefault(prefix+".certifcate", cert)
	v.SetDefault(prefix+".certifcate_password", psw)

	_ = v.BindEnv(prefix+".url", "PMLP_URL")
	_ = v.BindEnv(prefix+".certifcate", "PMLP_CERTIFICATE")
	_ = v.BindEnv(prefix+".certifcate_password", "PMLP_CERTIFICATE_PASSWORD")
	_ = v.BindEnv(prefix+".skip_verify", "PMLP_SKIP_TLS_VERIFY")
}

func (c *Configuration) Validate(valid *validation.Validate) error {
	return valid.Struct(c)
}
