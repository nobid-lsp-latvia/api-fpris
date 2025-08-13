// SPDX-License-Identifier: EUPL-1.2

package responses

import (
	"encoding/xml"

	"git.zzdats.lv/edim/api-fpris/utils"
)

// PMLPResponse contains person data from PMLP
type PMLPResponse struct {
	// PGivenName represents persons name
	GivenName string `json:"given_name"`
	// FamilyName represents person surname
	FamilyName string `json:"family_name"`
	// Nacionality represents person nationality
	Nationality string `json:"nationality"`
	// BirthDate represents person birth date
	BirthDate utils.Date `json:"birth_date"`
	// PersonalAdministrativeNumber represents person personal administrative number
	PersonalAdministrativeNumber string `json:"personal_administrative_number"`
	// BirthPlace represents person birth place
	BirthPlace string `json:"birth_place"`
	// BirthCountry represents person birth country
	BirthCountry string `json:"birth_country"`
	// IssuingAuthority represents persons document issuing country
	IssuingAuthority string `json:"issuing_authority"`
	// IssuingCountry represents persons document issuing country
	IssuingCountry string `json:"issuing_country"`
	// IssuanceDate represents issuance date - current date
	IssuanceDate utils.Date `json:"issuance_date"`
	// ExpiryDate represents document expiry date
	ExpiryDate utils.Date `json:"expiry_date"`
	// AgeOver18 represents if is person older that 18 years
	AgeOver18 bool `json:"age_over_18"`
}

type PMLPOriginResponse struct {
	XMLName                             xml.Name                  `xml:"GetRequest117ResponseStructure"`
	PersonCodeErrorList                 PersonCodeErrorList       `xml:"PersonCodeErrorList"`
	Request117NameDataList              NameDataList              `xml:"Request117NameDataList"`
	Request117CitizenshipDataList       CitizenshipDataList       `xml:"Request117CitizenshipDataList"`
	Request117BirthDateAndPlaceDataList BirthDateAndPlaceDataList `xml:"Request117BirthDateAndPlaceDataList"`
}

type PersonCodeErrorList struct {
	PersonCodeError []PersonCodeError `xml:"PersonCodeError"`
}

type PersonCodeError struct {
	PersonCode string `xml:"PersonCode"`
	ErrorCode  string `xml:"ErrorCode"`
	ErrorText  string `xml:"ErrorText"`
}

type NameDataList struct {
	Request117NameData []NameData `xml:"Request117NameData"`
}

type NameData struct {
	RequestedPersonCode string `xml:"RequestedPersonCode"`
	FirstName           string `xml:"FirstName"`
	LastName            string `xml:"LastName"`
	OtherNames          string `xml:"OtherNames"`
}

type CitizenshipDataList struct {
	Request117CitizenshipData []CitizenshipData `xml:"Request117CitizenshipData"`
}

type CitizenshipData struct {
	RequestedPersonCode string `xml:"RequestedPersonCode"`
	CountryCode         string `xml:"CountryCode"`
	CountryName         string `xml:"CountryName"`
}

type BirthDateAndPlaceDataList struct {
	Request117BirthDateAndPlaceData []BirthDateAndPlaceData `xml:"Request117BirthDateAndPlaceData"`
}

type BirthDateAndPlaceData struct {
	RequestedPersonCode   string `xml:"RequestedPersonCode"`
	BirthDate             string `xml:"BirthDate"`
	BirthPlaceCountryCode string `xml:"BirthPlaceCountryCode"`
	BirthPlaceCountryName string `xml:"BirthPlaceCountryName"`
	BirthPlaceFormatted   string `xml:"BirthPlaceFormatted"`
}
