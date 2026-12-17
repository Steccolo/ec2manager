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

### Temi

Dal menu **Tema** scegli uno dei 7 temi: Light migliorato (predefinito), Light, AWS Console,
Solarized Light, Dark Slate, Nord, Solarized Dark. La scelta viene ricordata al riavvio.
I colori vengono dai mockup Penpot del progetto e sono definiti in `themes.go`.

### Windows: "Windows ha protetto il PC"

L'eseguibile non è firmato, quindi SmartScreen può bloccarlo se è stato scaricato o copiato da
un altro computer. Clicca **Ulteriori informazioni → Esegui comunque**, oppure prima di avviarlo:
tasto destro sul file → **Proprietà** → spunta **Sblocca** → OK.

### Windows con Smart App Control attivo

Smart App Control blocca ogni eseguibile non firmato, senza un "Esegui comunque": l'`.exe` non
parte, e su quel PC non si può nemmeno compilare (il linker di Go viene bloccato). Per non
disattivarlo, esegui la versione Linux dentro WSL: WSLg ne mostra la finestra su Windows come
una normale applicazione, e Smart App Control non controlla gli eseguibili Linux.

1. Installa WSL (una sola volta) da PowerShell **come amministratore**, poi riavvia:

   ```
   wsl --install
   ```

   Al primo avvio di Ubuntu scegli nome utente e password.
2. Apri **Ubuntu** dal menu Start e lancia lo script di installazione dal repository:

   ```
   cd /mnt/d/Git/ec2manager
   ./wsl/install.sh
   ```

   Lo script installa compilatore e librerie, Go se serve, compila EC2 Manager, lo installa in
   `/usr/local/bin` e collega `~/.aws` alla cartella `.aws` di Windows, così profili e
   credenziali sono gli stessi.
3. Avvia **EC2 Manager** dal menu Start di Windows (la voce la crea WSLg, di solito con
   "(Ubuntu)" nel nome), oppure da PowerShell con `wsl -e ec2manager`.

Per aggiornare dopo un `git pull`, rilancia `./wsl/install.sh`.

L'alternativa senza WSL è firmare l'`.exe` con un certificato di firma del codice riconosciuto
da Microsoft (per esempio Azure Artifact Signing, a pagamento): un certificato autofirmato non
basta.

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
