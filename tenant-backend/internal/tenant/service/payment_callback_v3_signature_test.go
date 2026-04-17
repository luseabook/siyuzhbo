package service

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"testing"
	"time"

	tenantModels "live-commerce-tenant/internal/tenant/models"
)

func generateTestCertificatePEM(t *testing.T) (string, *rsa.PrivateKey) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(123456),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	return string(certPEM), privateKey
}

func buildSignedHeaders(t *testing.T, privateKey *rsa.PrivateKey, body string, serial string) map[string]string {
	t.Helper()

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonce := "nonce-test"
	message := fmt.Sprintf("%s\n%s\n%s\n", timestamp, nonce, body)
	hash := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		t.Fatalf("sign message: %v", err)
	}

	return map[string]string{
		"Wechatpay-Timestamp": timestamp,
		"Wechatpay-Nonce":     nonce,
		"Wechatpay-Signature": base64.StdEncoding.EncodeToString(signature),
		"Wechatpay-Serial":    serial,
	}
}

func TestVerifyWechatV3Signature_ValidSignaturePasses(t *testing.T) {
	service := &PaymentCallbackService{}
	body := `{"id":"event-id"}`
	platformCertPEM, privateKey := generateTestCertificatePEM(t)
	headers := buildSignedHeaders(t, privateKey, body, "platform-serial")

	if err := service.verifyWechatV3Signature(headers, body, platformCertPEM); err != nil {
		t.Fatalf("expected valid signature, got error: %v", err)
	}
}

func TestVerifyWechatV3Signature_TamperedBodyRejected(t *testing.T) {
	service := &PaymentCallbackService{}
	originalBody := `{"id":"event-id"}`
	tamperedBody := `{"id":"tampered"}`
	platformCertPEM, privateKey := generateTestCertificatePEM(t)
	headers := buildSignedHeaders(t, privateKey, originalBody, "platform-serial")

	if err := service.verifyWechatV3Signature(headers, tamperedBody, platformCertPEM); err == nil {
		t.Fatal("expected tampered body verification to fail")
	}
}

func TestVerifyWechatV3SignatureForMerchant_WrongSerialRejected(t *testing.T) {
	service := &PaymentCallbackService{}
	body := `{"id":"event-id"}`
	platformCertPEM, privateKey := generateTestCertificatePEM(t)
	headers := buildSignedHeaders(t, privateKey, body, "serial-from-header")

	merchant := &tenantModels.WechatMerchantAccount{
		ID:                "merchant-1",
		PlatformPublicKey: platformCertPEM,
		PlatformSerialNo:  "serial-from-config",
	}

	if err := service.verifyWechatV3SignatureForMerchant(headers, body, merchant); err == nil {
		t.Fatal("expected serial mismatch to fail verification")
	}
}

func TestVerifyWechatV3SignatureForMerchant_MissingPlatformKeyRejected(t *testing.T) {
	service := &PaymentCallbackService{}
	body := `{"id":"event-id"}`
	headers := map[string]string{
		"Wechatpay-Timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"Wechatpay-Nonce":     "nonce-test",
		"Wechatpay-Signature": "invalid-signature",
		"Wechatpay-Serial":    "serial",
	}

	merchant := &tenantModels.WechatMerchantAccount{
		ID:                "merchant-1",
		PlatformPublicKey: "",
		PlatformSerialNo:  "serial",
	}

	if err := service.verifyWechatV3SignatureForMerchant(headers, body, merchant); err == nil {
		t.Fatal("expected missing platform key to fail verification")
	}
}
