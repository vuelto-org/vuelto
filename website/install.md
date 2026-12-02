# 🔧 Installation

This guide assumes you have the latest version of Golang installed on your system, if not, [refer to this page and follow the instructions for your platform](https://go.dev/dl/).

## 📦 Go package

We have a Go package published, so run this command to add Vuelto to your `go.mod`:

```bash
go get vuelto.pp.ua@latest
```

## 🐧 Linux

You need to have xorg-dev packages installed.

On Debian and derivate distributions like Ubuntu and Linux Mint the xorg-dev meta-package pulls in the development packages for all of X11.

```bash
sudo apt install xorg-dev libasound2-dev
```

On Fedora and derivatives like Red Hat the X11 extension packages libXcursor-devel, libXi-devel, libXinerama-devel and libXrandr-devel required by GLFW pull in all its other dependencies.

```bash
sudo dnf install libXcursor-devel libXi-devel libXinerama-devel libXrandr-devel alsa-lib-devel
```

For Nix/NixOS machines we have a `shell.nix` file in the repo, containing all the dependencies you need to get started.

## 🍎 Mac

No extra dependencies are needed on macOS.

## 🪟 Windows

In Windows, no extra C compiler or toolchain is required. Your graphics driver should be already installed, however we still recommend to ensure it's up to date.
