# EC2 Manager

GUI Windows nativa (Win32) per avviare, fermare e riavviare istanze EC2.
Usa **walk**: niente GCC, niente OpenGL, nessuna dipendenza esterna a runtime.

---

## Prerequisiti

- [Go >= 1.26](https://go.dev/dl/) (basta l'installer standard; lo richiede `golang.org/x/sys`)

---

## Build

Apri un terminale (cmd o PowerShell) nella cartella del progetto:

```
go mod tidy
go generate ./...
go build -trimpath -ldflags="-s -w -H windowsgui" -o ec2manager.exe .
```

- `go generate` compila `ec2manager.manifest` in `rsrc.syso`, che `go build` include
  nell'eseguibile. **Non saltarlo**: walk richiede Common Controls v6 e senza manifest
  l'applicazione non si avvia.
  In alternativa puoi copiare il manifest accanto all'eseguibile come `ec2manager.exe.manifest`.
- `-H windowsgui` evita che si apra una finestra console dietro la GUI.

Da Git Bash (o da Linux/macOS, in cross-compilazione) puoi usare lo script, che esegue anche `go vet` e i test:

```
./build.sh
```

Per lanciare solo i test: `go test ./...`

---

## Utilizzo

1. Configura le credenziali con `aws configure` o `aws configure sso`. Vengono letti i profili
   di `%USERPROFILE%\.aws\credentials` e `%USERPROFILE%\.aws\config`, oppure dei file indicati da
   `AWS_SHARED_CREDENTIALS_FILE` e `AWS_CONFIG_FILE`.
2. Lancia `ec2manager.exe`.
3. Seleziona il **profilo**. Se il profilo ha una regione configurata, viene preselezionata.
4. Clicca **Aggiorna**.
5. Seleziona un'istanza e usa **Avvia / Ferma / Riavvia**.

I pulsanti si abilitano in base allo stato dell'istanza. Dopo un comando la tabella si aggiorna
da sola finché l'istanza non raggiunge uno stato stabile (massimo 3 minuti).
Ogni chiamata ad AWS ha un timeout di 30 secondi.

Per i profili SSO esegui prima `aws sso login --profile <nome>`.

---

## Permessi IAM minimi

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": [
      "ec2:DescribeInstances",
      "ec2:StartInstances",
      "ec2:StopInstances",
      "ec2:RebootInstances"
    ],
    "Resource": "*"
  }]
}
```
