# EC2 Manager

GUI multipiattaforma (Windows, Linux, macOS) per avviare, fermare e riavviare istanze EC2,
basata su [Fyne](https://fyne.io).

---

## Build

Fyne usa OpenGL tramite CGO, quindi serve un compilatore C. Il modo più semplice è Docker:

```
./build.sh
```

Costruisce un'immagine con Go, gcc, le librerie X11/Wayland/OpenGL e MinGW (`build.Dockerfile`),
esegue `go vet` e i test e produce in `dist/`:

- `ec2manager-linux-amd64`
- `ec2manager-windows-amd64.exe`

Sul sistema serve solo Docker. La prima build richiede diversi minuti; le successive usano la
cache nel volume Docker `ec2manager-gocache`.

### Build nativa

```
./build.sh --native
```

Compila per il sistema corrente con il compilatore C locale:

- **Linux (Debian/Ubuntu):** `sudo apt install gcc pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`
- **Windows:** Go e un gcc MinGW-w64 (es. MSYS2), da Git Bash.
- **macOS:** Xcode Command Line Tools (`xcode-select --install`). macOS non si può
  cross-compilare da Linux/Windows: va compilato su un Mac.

---

## Utilizzo

1. Configura le credenziali con `aws configure` o `aws configure sso`. Vengono letti i profili
   di `~/.aws/credentials` e `~/.aws/config` (su Windows `%USERPROFILE%\.aws\...`), oppure dei
   file indicati da `AWS_SHARED_CREDENTIALS_FILE` e `AWS_CONFIG_FILE`.
2. Lancia l'eseguibile per il tuo sistema.
3. Seleziona il **profilo**. Se il profilo ha una regione configurata, viene preselezionata.
4. Clicca **Aggiorna**.
5. Seleziona un'istanza e usa **Avvia / Ferma / Riavvia**.

I pulsanti si abilitano in base allo stato dell'istanza. Dopo un comando la tabella si aggiorna
da sola finché l'istanza non raggiunge uno stato stabile (massimo 3 minuti).
Ogni chiamata ad AWS ha un timeout di 30 secondi.

Per i profili SSO esegui prima `aws sso login --profile <nome>`.

### Windows: "Windows ha protetto il PC"

L'eseguibile non è firmato, quindi SmartScreen può bloccarlo se è stato scaricato o copiato da
un altro computer. Clicca **Ulteriori informazioni → Esegui comunque**, oppure prima di avviarlo:
tasto destro sul file → **Proprietà** → spunta **Sblocca** → OK.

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
