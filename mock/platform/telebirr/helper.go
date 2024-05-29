package telebirr

const (
	ErrDataToLarge     = "message too long for RSA public key size"
	ErrDataLen         = "data length error"
	ErrDataBroken      = "data broken, first byte is not zero"
	ErrKeyPairDismatch = "data is not encrypted by the private key"
	ErrDecryption      = "decryption error"
	ErrPublicKey       = "get public key error"
)
