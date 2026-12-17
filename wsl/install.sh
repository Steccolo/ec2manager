#!/usr/bin/env bash
# Installa EC2 Manager dentro WSL (Ubuntu/Debian), per usarlo su Windows
# senza disattivare Smart App Control: il programma è un eseguibile Linux,
# mostrato su Windows da WSLg, quindi Smart App Control non lo blocca.
#
# Uso, da un terminale WSL:
#   cd /mnt/d/Git/ec2manager      # o dove si trova il repository
#   ./wsl/install.sh
#
# Lo script:
#   1. installa compilatore e librerie grafiche (apt)
#   2. installa Go se manca o è più vecchio di 1.26
#   3. compila e installa /usr/local/bin/ec2manager
#   4. crea la voce di menu: WSLg la aggiunge al menu Start di Windows
#   5. collega ~/.aws alle credenziali AWS di Windows, se ~/.aws non esiste

set -euo pipefail
cd "$(dirname "$0")/.."

GO_VERSION=1.27.5
MIN_GO_MINOR=26

if ! grep -qi microsoft /proc/version 2>/dev/null; then
  echo "Attenzione: non sembra di essere in WSL; continuo comunque." >&2
fi

echo "==> Pacchetti di sistema (serve la password di sudo)..."
sudo apt-get update -q
sudo apt-get install -y -q --no-install-recommends \
  ca-certificates curl git gcc pkg-config \
  libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev

go_ok() {
  command -v go >/dev/null || return 1
  local minor
  minor="$(go env GOVERSION | sed -E 's/^go1\.([0-9]+).*/\1/')"
  [ "$minor" -ge "$MIN_GO_MINOR" ] 2>/dev/null
}

export PATH="/usr/local/go/bin:$PATH"
if ! go_ok; then
  echo "==> Installazione di Go ${GO_VERSION} in /usr/local/go..."
  tmp="$(mktemp -d)"
  curl -fsSL -o "$tmp/go.tgz" "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz"
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "$tmp/go.tgz"
  rm -rf "$tmp"
  if ! grep -q '/usr/local/go/bin' "$HOME/.profile" 2>/dev/null; then
    echo 'export PATH="/usr/local/go/bin:$PATH"' >> "$HOME/.profile"
  fi
fi
go version

echo "==> Compilazione..."
./build.sh --native

echo "==> Installazione in /usr/local/bin/ec2manager..."
sudo install -m 755 dist/ec2manager-linux-amd64 /usr/local/bin/ec2manager

echo "==> Voce nel menu Start..."
sudo tee /usr/share/applications/ec2manager.desktop >/dev/null <<'EOF'
[Desktop Entry]
Type=Application
Name=EC2 Manager
Comment=Avvia, ferma e riavvia istanze EC2
Exec=/usr/local/bin/ec2manager
Terminal=false
Categories=Utility;Network;
EOF

echo "==> Credenziali AWS..."
if [ -e "$HOME/.aws" ]; then
  echo "    ~/.aws esiste già: lo lascio com'è."
else
  winprofile="$( (cd /mnt/c && cmd.exe /c 'echo %USERPROFILE%') 2>/dev/null | tr -d '\r' || true)"
  winaws=""
  if [ -n "$winprofile" ]; then
    winaws="$(wslpath "$winprofile")/.aws"
  fi
  if [ -n "$winaws" ] && [ -d "$winaws" ]; then
    ln -s "$winaws" "$HOME/.aws"
    echo "    ~/.aws -> $winaws (stesse credenziali e profili di Windows)"
  else
    echo "    Cartella .aws di Windows non trovata: configura le credenziali in WSL" >&2
    echo "    (aws configure) oppure crea il collegamento a mano." >&2
  fi
fi

echo ""
echo "Fatto. Avvia \"EC2 Manager\" dal menu Start di Windows (può servire qualche"
echo "secondo perché compaia), oppure da PowerShell con:  wsl -e ec2manager"
