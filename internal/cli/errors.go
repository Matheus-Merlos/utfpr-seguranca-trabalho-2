package cli

import "errors"

var (
	ErrInvalidSignature     = errors.New("Assinatura CA inválida, certificado provavelmente auto-assinado ou adulterado")
	ErrHashMismatch         = errors.New("Hash não corresponde à mensagem")
	ErrInvalidPadding       = errors.New("Padding inválido ou mensagem adulterada")
	ErrInvalidCertificate   = errors.New("Certificado inválido, corrompido, ou adulterado")
	ErrInvalidKey           = errors.New("Erro ao descriptografar chave AES: chave corrompida ou indesejada")
	ErrInvalidHashSignature = errors.New("Assinatura de hash inválida, remitente não autenticado")

	ErrDirectoryRead        = errors.New("Erro ao ler diretório")
	ErrPathStat             = errors.New("Erro ao verificar caminho")
	ErrDirectoryCreate      = errors.New("Erro ao criar diretório")
	ErrDataDirectoryMissing = errors.New("Diretório 'data' não existe, inicialize o projeto antes de continuar")
	ErrNoMessageSent        = errors.New("O arquivo 'message.json' não existe, envie uma mensagem antes")

	ErrUserAborted = errors.New("user_aborted")
)
