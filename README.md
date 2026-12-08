Simulador de comunicação segura em Go, desenvolvido para a disciplina de Segurança e Auditoria de Sistemas da UTFPR.

Demonstra na prática:

- Criptografia híbrida (RSA + AES-256)
- Certificados digitais (X.509) com hierarquia de AC
- Assinatura e verificação de hash (SHA-256)
- Simulação de ataques (adulteração de mensagem, IV, hash, assinatura, etc)

---

### Tecnologias

- **Go** 1.26+
- CLI interativa com [Huh](https://github.com/charmbracelet/huh)
- Criptografia nativa (`crypto/rsa`, `crypto/aes`, `crypto/x509`)

---

### Como Compilar

```bash
# Clone o repositório
git clone https://github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2.git
cd utfpr-seguranca-trabalho-2

# Compile
go build -o seguranca .
```

---

### Como Usar

```bash
./seguranca
```

O programa apresenta um menu interativo:

1. **Inicializar Ambiente** - Gera chaves RSA e certificados para Alice, Bob, Mallory e a AC
2. **Enviar mensagem** - Alice (ou Mallory) envia uma mensagem criptografada para Bob
3. **Bob: receber e verificar** - Bob descriptografa e valida certificado, hash e assinatura
4. **Adulterar pacote** - Simula ataques (altera IV, mensagem, hash, assinatura, etc)

---

### Estrutura

```
├── main.go                 # Entrada e menu principal
├── internal/
│   ├── cli/                # Interface de linha de comando
│   │   ├── init.go         # Inicialização de chaves/certificados
│   │   ├── send.go         # Envio de mensagem
│   │   ├── receive.go      # Recebimento e validação
│   │   └── hack.go         # Simulação de ataques
│   └── crypto/             # Funções de criptografia
│       ├── assymetry.go    # RSA
│       ├── symmetry.go     # AES-256
│       ├── certificate.go  # X.509
│       └── hash.go         # SHA-256
└── data/                   # Chaves, certificados e mensagens
    ├── ac/                 # Autoridade Certificadora
    ├── alice/              # Chaves e certificado de Alice
    ├── bob/                # Chaves de Bob
    └── mallory/            # Chaves e certificado de Mallory
```
