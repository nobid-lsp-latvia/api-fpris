// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"errors"
	"time"

	"git.zzdats.lv/edim/api-fpris/routes/responses"
	"git.zzdats.lv/edim/api-fpris/utils"
	"go.uber.org/zap"

	"azugo.io/azugo"
	"azugo.io/core/http"
	"github.com/biter777/countries"
	"github.com/valyala/fasthttp"
)

// @personId personID
// @title Get person data from PMLP
// @description Method return person data from PMLP
// @success 200 PMLPResponse responses.PMLPResponse "Get person data from PMLP"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 404 {empty} "Not found"
// @failure 500 string string "Internal server error"
// @route /1.0/pid [get].
func (r *router) pid(ctx *azugo.Context) {

	pmlpresult, err := r.PmlpService().GetPMLPData(ctx, ctx.User().Claim("code")[0])
	if err != nil {
		if errors.Is(err, http.NotFoundError{}) {
			ctx.StatusCode(fasthttp.StatusNotFound)
			ctx.Text("Data about person not found")

			return
		}

		ctx.Error(err)
		return
	}

	// skatamies vai ir atbildē "errors" bloks PNOLV32211258770
	// ja ir, tad ir atbilde ar http 200, bet ar kļūdu
	if len(pmlpresult.PersonCodeErrorList.PersonCodeError) > 0 {
		ctx.Error(errors.New(pmlpresult.PersonCodeErrorList.PersonCodeError[0].ErrorText))
		ctx.Text(pmlpresult.PersonCodeErrorList.PersonCodeError[0].ErrorText)
		ctx.StatusCode(fasthttp.StatusNotFound)
		return
	}

	nationality := countries.ByName(pmlpresult.Request117CitizenshipDataList.Request117CitizenshipData[0].CountryCode)
	birthCountry := countries.ByName(pmlpresult.Request117BirthDateAndPlaceDataList.Request117BirthDateAndPlaceData[0].BirthPlaceCountryCode)
	birthDateXMLValue := pmlpresult.Request117BirthDateAndPlaceDataList.Request117BirthDateAndPlaceData[0].BirthDate

	birthDate, err := time.Parse(time.RFC3339, birthDateXMLValue)
	if err != nil {
		ctx.Log().Error("Error parsing birth date:", zap.String("response", err.Error()))
		return
	}

	eighteenYearsAgo := time.Now().AddDate(-18, 0, 0)

	response := &responses.PMLPResponse{}
	response.GivenName = pmlpresult.Request117NameDataList.Request117NameData[0].FirstName
	if pmlpresult.Request117NameDataList.Request117NameData[0].OtherNames != "" {
		response.GivenName = response.GivenName + " " + pmlpresult.Request117NameDataList.Request117NameData[0].OtherNames
	}
	response.FamilyName = pmlpresult.Request117NameDataList.Request117NameData[0].LastName
	response.Nationality = nationality.Alpha2()
	response.BirthDate = utils.Date(birthDate)
	response.PersonalAdministrativeNumber = pmlpresult.Request117NameDataList.Request117NameData[0].RequestedPersonCode
	response.BirthPlace = pmlpresult.Request117BirthDateAndPlaceDataList.Request117BirthDateAndPlaceData[0].BirthPlaceCountryName
	response.BirthCountry = birthCountry.Alpha2()
	response.IssuingAuthority = "Pilsonības un migrācijas lietu pārvalde"
	response.IssuingCountry = "LV"
	response.IssuanceDate = utils.Date(time.Now())
	response.ExpiryDate = utils.Date(time.Now().AddDate(1, 0, 0))
	response.AgeOver18 = birthDate.Before(eighteenYearsAgo)

	ctx.JSON(response)
}
