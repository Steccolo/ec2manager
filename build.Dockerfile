# Ambiente di build per EC2 Manager (Fyne richiede CGO):
# gcc + librerie X11/OpenGL per Linux, mingw-w64 per la cross-compilazione Windows.
FROM golang:1.27-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
        pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev \
        gcc-mingw-w64-x86-64 \
    && rm -rf /var/lib/apt/lists/*
