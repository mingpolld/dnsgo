package ssl

import (
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

// CertResult holds the parsed SSL/TLS leaf certificate details
type CertResult struct {
	ExpiryDate    *time.Time `json:"expiry_date"`
	DaysRemaining int        `json:"days_remaining"`
	Issuer        string     `json:"issuer"`
	Status        string     `json:"status"` // normal, expiring_soon, expired, check_failed
	Error         string     `json:"error,omitempty"`
}

// CheckCert performs a lightweight TCP+TLS handshake on port 443 (no HTTP request)
// to inspect the leaf certificate's expiration date and issuer.
func CheckCert(domain string, noticeDays int) (*CertResult, error) {
	domain = strings.TrimSpace(strings.ToLower(domain))
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	if idx := strings.Index(domain, "/"); idx != -1 {
		domain = domain[:idx]
	}
	if idx := strings.Index(domain, ":"); idx != -1 {
		domain = domain[:idx]
	}

	if noticeDays <= 0 {
		noticeDays = 14
	}

	dialer := &net.Dialer{Timeout: 8 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", domain+":443", &tls.Config{
		ServerName:         domain,
		InsecureSkipVerify: true, // Allow inspecting expired or self-signed certs
	})
	if err != nil {
		return &CertResult{
			DaysRemaining: -1,
			Status:        "check_failed",
			Error:         fmt.Sprintf("TLS handshake failed: %v", err),
		}, err
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		err := fmt.Errorf("no peer certificates returned")
		return &CertResult{
			DaysRemaining: -1,
			Status:        "check_failed",
			Error:         err.Error(),
		}, err
	}

	leaf := certs[0]
	expiry := leaf.NotAfter.UTC()
	days := int(time.Until(expiry).Hours() / 24)

	issuer := leaf.Issuer.CommonName
	if issuer == "" && len(leaf.Issuer.Organization) > 0 {
		issuer = leaf.Issuer.Organization[0]
	}

	status := "normal"
	if days < 0 {
		status = "expired"
	} else if days <= noticeDays {
		status = "expiring_soon"
	}

	return &CertResult{
		ExpiryDate:    &expiry,
		DaysRemaining: days,
		Issuer:        issuer,
		Status:        status,
	}, nil
}
