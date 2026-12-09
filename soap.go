package main

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type soapEnvelope struct {
	Body struct {
		Fault *struct {
			FaultString string `xml:"faultstring"`
		} `xml:"Fault"`
		ExecuteCommandResponse struct {
			Return string `xml:"executeCommandResponse>return"`
		} `xml:"Body"`
	} `xml:"Envelope"`
}

func soapEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;",
		`"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

// soapCommand выполняет консольную команду worldserver через SOAP.
func soapCommand(command string) (string, error) {
	envelope := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"
 xmlns:ns1="urn:TC">
<SOAP-ENV:Header><ns1:clientInfo><ns1:name>SOAP</ns1:name><ns1:version>3</ns1:version></ns1:clientInfo></SOAP-ENV:Header>
<SOAP-ENV:Body><ns1:executeCommand><ns1:command>%s</ns1:command></ns1:executeCommand></SOAP-ENV:Body>
</SOAP-ENV:Envelope>`, soapEscape(command))

	req, err := http.NewRequest("POST",
		"http://"+cfg.SoapHost+":"+cfg.SoapPort+"/",
		strings.NewReader(envelope))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", "")
	req.SetBasicAuth(cfg.SoapUser, cfg.SoapPass)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return "", fmt.Errorf("SOAP 401: отвергнут логин/пароль SOAP-аккаунта")
	}

	var env soapEnvelope
	if err := xml.NewDecoder(resp.Body).Decode(&env); err != nil {
		return "", fmt.Errorf("неожиданный ответ SOAP: %v", err)
	}
	if env.Body.Fault != nil {
		return "", fmt.Errorf("SOAP: %s", env.Body.Fault.FaultString)
	}
	return env.Body.ExecuteCommandResponse.Return, nil
}
