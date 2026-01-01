package client

import (
	"context"
	"time"

	"github.com/hooklift/gowsdl/soap"
	"github.com/xyzale/go-vies/pkg/vies"
)

const (
	serviceURL = "http://ec.europa.eu/taxation_customs/vies/services/checkVatService"
)

type Client struct {
	maxTimeout time.Duration
	viesClient vies.CheckVatPortType
}

// ValidateVATNumber validates a VAT number against the EU VIES service
func (c *Client) ValidateVATNumber(ctx context.Context, countryCode, vatNumber string) (*vies.CheckVatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.maxTimeout)
	defer cancel()

	request := &vies.CheckVat{
		CountryCode: countryCode,
		VatNumber:   vatNumber,
	}

	return c.viesClient.CheckVatContext(ctx, request)
}

// NewClient creates a new VIES SOAP client
func NewClient(maxTimeout time.Duration) *Client {
	// Create a SOAP client with the service URL
	soapClient := soap.NewClient(serviceURL)

	// Initialize the VIES port type with the SOAP client
	viesClient := vies.NewCheckVatPortType(soapClient)

	return &Client{
		viesClient: viesClient,
		maxTimeout: maxTimeout,
	}
}
