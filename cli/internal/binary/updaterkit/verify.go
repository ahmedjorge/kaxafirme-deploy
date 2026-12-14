package updaterkit

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Verify checks the detached KXF signature (the .sig written by `kxf sign` for non-Windows
// files): the digest matches data, the certificate chains to the pinned root and the RSA
// signature is valid. rootSHA256 is the hex SHA-256 of the root certificate (DER).
func Verify(data, sig []byte, rootSHA256 string, now time.Time) error {
	var s struct {
		Algorithm   string `json:"algorithm"`
		SHA256      string `json:"sha256"`
		Signature   string `json:"signature"`
		Certificate string `json:"certificate"`
		Root        string `json:"root"`
	}
	if err := json.Unmarshal(sig, &s); err != nil || s.Algorithm != "RSA-SHA256" {
		return errors.New("invalid update signature")
	}
	digest := sha256.Sum256(data)
	if !strings.EqualFold(s.SHA256, hex.EncodeToString(digest[:])) {
		return errors.New("update manifest does not match its signature")
	}
	rootDER, err1 := base64.StdEncoding.DecodeString(s.Root)
	leafDER, err2 := base64.StdEncoding.DecodeString(s.Certificate)
	signature, err3 := base64.StdEncoding.DecodeString(s.Signature)
	if err1 != nil || err2 != nil || err3 != nil {
		return errors.New("invalid update signature")
	}
	pin := sha256.Sum256(rootDER)
	if rootSHA256 == "" || !strings.EqualFold(rootSHA256, hex.EncodeToString(pin[:])) {
		return errors.New("update signed under another KXF root")
	}
	root, err := x509.ParseCertificate(rootDER)
	if err != nil {
		return err
	}
	leaf, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return err
	}
	if err = leaf.CheckSignatureFrom(root); err != nil {
		return errors.New("update certificate was not issued by the KXF root")
	}
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return errors.New("update certificate is not valid now")
	}
	key, ok := leaf.PublicKey.(*rsa.PublicKey)
	if !ok {
		return errors.New("update certificate does not use RSA")
	}
	return rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature)
}
