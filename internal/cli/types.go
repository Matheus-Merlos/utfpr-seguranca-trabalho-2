package cli

type Message struct {
	SenderCertificate []byte `json:"senderCertificate"`
	Signature         []byte `json:"signature"`
	EncriptedAESKey   []byte `json:"encryptedAESKey"`
	IV                []byte `json:"iv"`
	Message           []byte `json:"message"`
	Hash              []byte `json:"hash"`
	Sender            string `json:"sender"`
}
