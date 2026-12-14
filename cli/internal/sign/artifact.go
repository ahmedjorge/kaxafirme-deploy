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

// Artifact signs PE files using Authenticode and other binaries with a detached RSA/SHA256
// signature. The private key remains with KXF. Detached certificates are evidence, not trust roots.
func Artifact(path, product, platform string, env func(string) string, out, stderr io.Writer) error {
	if platform == "windows" {
		if Main([]string{"--product", product, path}, env, out, stderr) != 0 {
			return fmt.Errorf("A assinatura Authenticode pelo KXF falhou / KXF Authenticode signing failed: %s", path)
		}
		return nil
	}
	if env("KXF_URL") == "" || env("KXF_SIGN_TOKEN") == "" {
		return fmt.Errorf("Defina KXF_URL e KXF_SIGN_TOKEN para assinar os binários / KXF_URL and KXF_SIGN_TOKEN are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c := newClient(env("KXF_URL"), env("KXF_SIGN_TOKEN"), 60*time.Second)
	identity, err := c.certificate(ctx, product)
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
