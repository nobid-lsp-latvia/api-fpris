// SPDX-License-Identifier: EUPL-1.2

package pmlp

import (
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"strings"

	"git.zzdats.lv/edim/api-fpris/routes/responses"

	"azugo.io/azugo"
	"azugo.io/core"
	"azugo.io/core/cert"
	"go.uber.org/zap"

	"azugo.io/core/http"
	"github.com/beevik/etree"
)

type pmlpService struct {
	app    *core.App
	config *Configuration
	cert   *tls.Certificate
}

func newPmlpService(app *core.App, config *Configuration) (Service, error) {
	r := strings.NewReader(config.Certificate)

	cert, err := cert.ParseTLSCertificateFromReader(r, cert.Password([]byte(config.CertificatePassword)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse PMLP client authentification certificate: %w", err)
	}

	return &pmlpService{
		app:    app,
		config: config,
		cert:   cert,
	}, nil
}

func (s *pmlpService) GetPMLPData(ctx *azugo.Context, code string) (*responses.PMLPOriginResponse, error) {
	response, err := s.GetData(ctx, code)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func formatFuncBody(code string) (string, error) {
	soapfuncxml := "<GetRequest117RequestStructure xmlns='urn:pmlp:fpris' " +
		"xmlns:i='http://www.w3.org/2001/XMLSchema-instance'><PersonCodeList>" +
		"<PersonCode></PersonCode>" +
		"</PersonCodeList></GetRequest117RequestStructure>"

	doc := etree.NewDocument()
	err := doc.ReadFromBytes([]byte(soapfuncxml))
	if err != nil {
		return "", fmt.Errorf("failed to format input PMLP data: %w", err)
	}

	doc.FindElement("//PersonCode").SetText(code)
	return doc.WriteToString()
}

func (s *pmlpService) GetData(ctx *azugo.Context, code string) (*responses.PMLPOriginResponse, error) {
	ctx.Log().Debug("===> start get pmlp data")
	function := "GetRequest117"

	soapXmlFull := `
        <soap:Envelope
        xmlns:soap="http://www.w3.org/2003/05/soap-envelope"
        xmlns:tem="http://tempuri.org/"
        xmlns:a="http://www.w3.org/2005/08/addressing"
        xmlns:fpr="http://schemas.datacontract.org/2004/07/Fpris.Contracts.Integration">
           <soap:Header>
               <a:Action xmlns:a="http://www.w3.org/2005/08/addressing" soap:mustUnderstand="1">http://tempuri.org/IService/Execute</a:Action>
               <a:To xmlns:a="http://www.w3.org/2005/08/addressing" soap:mustUnderstand="1">` + s.config.URL + `</a:To>
           </soap:Header>
           <soap:Body>
              <tem:Execute>
                 <tem:request>
                  <fpr:Code>` + function + `</fpr:Code>
                    <fpr:Data></fpr:Data>
                    <fpr:Version>1</fpr:Version>
                 </tem:request>
              </tem:Execute>
           </soap:Body>
        </soap:Envelope>
		`
	doc := etree.NewDocument()
	err := doc.ReadFromBytes([]byte(soapXmlFull))
	if err != nil {
		ctx.Log().Debug("===> finish get pmlp data with error")
		return nil, fmt.Errorf("failed to format input PMLP data: %w", err)
	}

	soapfuncstr, err := formatFuncBody(code)
	if err != nil {
		ctx.Log().Debug("===> finish get pmlp data with error")
		return nil, fmt.Errorf("failed to format input PMLP data: %w", err)
	}

	doc.FindElement("//fpr:Data").SetCData(soapfuncstr)

	finalXML, err := doc.WriteToString()
	if err != nil {
		ctx.Log().Debug("===> finish get pmlp data with error")
		return nil, fmt.Errorf("failed to format final input PMLP data: %w", err)
	}

	config := &http.TLSConfig{
		InsecureSkipVerify: s.config.SkipVerify,
		Renegotiation:      tls.RenegotiateOnceAsClient,
	}

	if s.cert != nil {
		config.Certificates = append(config.Certificates, *s.cert)
	}

	client := ctx.HTTPClient().WithBaseURL(s.config.URL).WithOptions(config)

	result, err := client.Post("",
		[]byte(finalXML),
		http.WithHeader("Content-Type", "application/soap+xml; charset=utf-8"),
		http.WithHeader("SOAPAction", "http://tempuri.org/IService/Execute"),
		http.WithHeader("Accept", "gzip,deflate"),
	)
	if err != nil {
		ctx.Log().Debug("===> finish get pmlp data with error")
		return nil, err
	}

	docRes := etree.NewDocument()
	docRes.ReadFromBytes(result)
	el := docRes.FindElement("//b:Data")

	innerXML := el.Text()
	retData := &responses.PMLPOriginResponse{}
	err = xml.Unmarshal([]byte(innerXML), &retData)
	if err != nil {
		ctx.Log().Error("Error unmarshalling response data XML:", zap.String("response", err.Error()))
		ctx.Log().Debug("===> finish get pmlp data with error")
		return nil, err
	}

	ctx.Log().Debug("===> finish get pmlp data")
	return retData, nil
}
