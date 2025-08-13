// SPDX-License-Identifier: EUPL-1.2

package pmlp

import (
	"git.zzdats.lv/edim/api-fpris/routes/responses"

	"azugo.io/azugo"
	"azugo.io/core"
)

type Service interface {
	//Encrypt(plaintext, associatedData string) (string, error)
	//Decrypt(ciphertext, associatedData string) (string, error)
	GetPMLPData(ctx *azugo.Context, code string) (*responses.PMLPOriginResponse, error)
}

func New(app *core.App, config *Configuration) (Service, error) {
	return newPmlpService(app, config)
}
