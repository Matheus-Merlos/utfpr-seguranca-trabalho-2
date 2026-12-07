package cli

import "errors"

var (
	ErrInvalidSignature   = errors.New("Assinatura CA inválida, certificado provavelmente auto-assinado ou adulterado")
	ErrHashMismatch       = errors.New("Hash não corresponde à mensagem")
	ErrInvalidPadding     = errors.New("Padding inválido ou mensagem adulterada")
	ErrInvalidCertificate = errors.New("Certificado inválido, corrompido, ou adulterado")
	ErrInvalidKey         = errors.New("Erro ao descriptografar chave AES: chave corrompida ou indesejada")
)
