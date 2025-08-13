// SPDX-License-Identifier: EUPL-1.2

package requests

import "encoding/xml"

type GetRequest117RequestStructure struct {
	XMLName        xml.Name `xml:"GetRequest117RequestStructure"`
	PersonCodeList struct {
		PersonCode string `xml:"PersonCode"`
	} `xml:"PersonCodeList"`
}
