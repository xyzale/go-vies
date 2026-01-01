package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/xyzale/go-vies/pkg/vies"
)

// MockCheckVatPortType is a mock implementation of the CheckVatPortType interface
type MockCheckVatPortType struct {
	CheckVatContextFunc func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error)
	CheckVatFunc        func(request *vies.CheckVat) (*vies.CheckVatResponse, error)
}

func (m *MockCheckVatPortType) CheckVatContext(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
	if m.CheckVatContextFunc != nil {
		return m.CheckVatContextFunc(ctx, request)
	}
	return nil, errors.New("not implemented")
}

func (m *MockCheckVatPortType) CheckVat(request *vies.CheckVat) (*vies.CheckVatResponse, error) {
	if m.CheckVatFunc != nil {
		return m.CheckVatFunc(request)
	}
	return nil, errors.New("not implemented")
}

func (m *MockCheckVatPortType) CheckVatApprox(request *vies.CheckVatApprox) (*vies.CheckVatApproxResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockCheckVatPortType) CheckVatApproxContext(ctx context.Context, request *vies.CheckVatApprox) (*vies.CheckVatApproxResponse, error) {
	return nil, errors.New("not implemented")
}

// TestNewClient tests the initialization of a new Client
func TestNewClient(t *testing.T) {
	timeout := 10 * time.Second
	client := NewClient(timeout)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.maxTimeout != timeout {
		t.Errorf("expected timeout %v, got %v", timeout, client.maxTimeout)
	}

	if client.viesClient == nil {
		t.Fatal("viesClient should not be nil")
	}
}

// TestNewClientWithDifferentTimeouts tests that different timeouts are correctly set
func TestNewClientWithDifferentTimeouts(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{
			name:    "5 seconds",
			timeout: 5 * time.Second,
		},
		{
			name:    "30 seconds",
			timeout: 30 * time.Second,
		},
		{
			name:    "1 minute",
			timeout: 1 * time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.timeout)
			if client.maxTimeout != tt.timeout {
				t.Errorf("expected timeout %v, got %v", tt.timeout, client.maxTimeout)
			}
		})
	}
}

// TestValidateVATNumber_Success tests successful VAT validation
func TestValidateVATNumber_Success(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			return &vies.CheckVatResponse{
				CountryCode: "NL",
				VatNumber:   "123456789B01",
				Valid:       true,
				Name:        stringPtr("Example Company"),
				Address:     stringPtr("123 Main St"),
			}, nil
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "NL", "123456789B01")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("response should not be nil")
	}

	if !response.Valid {
		t.Errorf("expected Valid to be true, got %v", response.Valid)
	}

	if response.CountryCode != "NL" {
		t.Errorf("expected CountryCode 'NL', got '%s'", response.CountryCode)
	}

	if response.Name == nil || *response.Name != "Example Company" {
		t.Errorf("expected Name 'Example Company', got %v", response.Name)
	}
}

// TestValidateVATNumber_InvalidVAT tests validation of invalid VAT number
func TestValidateVATNumber_InvalidVAT(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			return &vies.CheckVatResponse{
				CountryCode: "FR",
				VatNumber:   "INVALID",
				Valid:       false,
			}, nil
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "FR", "INVALID")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("response should not be nil")
	}

	if response.Valid {
		t.Errorf("expected Valid to be false, got %v", response.Valid)
	}
}

// TestValidateVATNumber_ServiceError tests handling of service errors
func TestValidateVATNumber_ServiceError(t *testing.T) {
	expectedErr := errors.New("service unavailable")
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			return nil, expectedErr
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "DE", "123456789")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != expectedErr.Error() {
		t.Errorf("expected error '%v', got '%v'", expectedErr, err)
	}

	if response != nil {
		t.Errorf("expected response to be nil, got %v", response)
	}
}

// TestValidateVATNumber_ContextTimeout tests timeout handling
func TestValidateVATNumber_ContextTimeout(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			// Simulate a delay that exceeds the timeout
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}

	client := &Client{
		maxTimeout: 1 * time.Millisecond,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "IT", "123456789")

	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}

	if response != nil {
		t.Errorf("expected response to be nil, got %v", response)
	}
}

// TestValidateVATNumber_WithContextDeadline tests validation with explicit context deadline
func TestValidateVATNumber_WithContextDeadline(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			return &vies.CheckVatResponse{
				CountryCode: "BE",
				VatNumber:   "123456789",
				Valid:       true,
			}, nil
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	response, err := client.ValidateVATNumber(ctx, "BE", "123456789")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("response should not be nil")
	}
}

// TestValidateVATNumber_EmptyCountryCode tests validation with empty country code
func TestValidateVATNumber_EmptyCountryCode(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			// The service will handle empty country code
			return &vies.CheckVatResponse{
				Valid: false,
			}, nil
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "", "123456789")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("response should not be nil")
	}
}

// TestValidateVATNumber_EmptyVATNumber tests validation with empty VAT number
func TestValidateVATNumber_EmptyVATNumber(t *testing.T) {
	mockViesClient := &MockCheckVatPortType{
		CheckVatContextFunc: func(ctx context.Context, request *vies.CheckVat) (*vies.CheckVatResponse, error) {
			return &vies.CheckVatResponse{
				Valid: false,
			}, nil
		},
	}

	client := &Client{
		maxTimeout: 10 * time.Second,
		viesClient: mockViesClient,
	}

	response, err := client.ValidateVATNumber(context.Background(), "ES", "")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("response should not be nil")
	}
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}
