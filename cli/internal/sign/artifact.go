package sign

import (
	"context"
	"crypto"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// Check validates signing access before expensive preparation and cross-compilation.
func Check(product string, env func(string) string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c, err := configuredClient(ctx, env("KXF_URL"), env("KXF_SIGN_TOKEN"), product, 60*time.Second)
	if err != nil {
		return err
	}
	_, err = c.identity(ctx, product)
	return err
}

// Artifact signs PE files using Authenticode and other binaries with a detached RSA/SHA256
// signature. The private key remains with KXF. Detached certificates are evidence, not trust roots.
func Artifact(path, product, platform string, env func(string) string, out, stderr io.Writer) error {
	if platform == "windows" {
		if Main([]string{"--product", product, path}, env, out, stderr) != 0 {
			return fmt.Errorf("A assinatura Authenticode pelo KXF falhou / KXF Authenticode signing failed: %s", path)
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c, err := configuredClient(ctx, env("KXF_URL"), env("KXF_SIGN_TOKEN"), product, 60*time.Second)
	if err != nil {
		return err
	}
	identity, err := c.identity(ctx, product)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	f.Close()
	if err != nil {
		return err
	}
	digest := h.Sum(nil)
	signer := remoteSigner{ctx: ctx, client: c, product: product, leaf: identity.leaf, file: path, fileSHA256: hex.EncodeToString(digest)}
	signature, err := signer.Sign(nil, digest, crypto.SHA256)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(map[string]string{"algorithm": "RSA-SHA256", "sha256": hex.EncodeToString(digest), "signature": base64.StdEncoding.EncodeToString(signature), "certificate": base64.StdEncoding.EncodeToString(identity.leaf.Raw), "root": base64.StdEncoding.EncodeToString(identity.root.Raw)}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path+".sig", append(data, '\n'), 0644)
}

// Root returns the KXF root certificate (DER) that signs the product's certificates. Installers
// pin its SHA-256 so the updater only accepts update manifests signed under the same root.
func Root(product string, env func(string) string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c, err := configuredClient(ctx, env("KXF_URL"), env("KXF_SIGN_TOKEN"), product, 60*time.Second)
	if err != nil {
		return nil, err
	}
	id, err := c.identity(ctx, product)
	if err != nil {
		return nil, err
	}
	return id.root.Raw, nil
}
