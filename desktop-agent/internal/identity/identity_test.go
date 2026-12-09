package identity

import ("crypto/ed25519";"testing")
func TestEd25519KeySizes(t *testing.T) {
 if ed25519.PublicKeySize!=32 || ed25519.PrivateKeySize!=64 { t.Fatal("unexpected Ed25519 key sizes") }
}
