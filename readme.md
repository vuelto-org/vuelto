<!--  markdownlint-disable md033 -->

<div align="center">
  <img width="1400" alt="banner" src="https://github.com/vuelto-org/vuelto/raw/latest/website/logo/banner-dark.png#gh-dark-mode-only">
  <img width="1400" alt="banner" src="https://github.com/vuelto-org/vuelto/raw/latest/website/logo/banner-light.png#gh-light-mode-only">

[![GitHub last commit](https://img.shields.io/github/last-commit/vuelto-org/vuelto?style=for-the-badge)](https://github.com/vuelto-org/vuelto)
[![License](https://img.shields.io/badge/license-VL--Cv1.1-blue?style=for-the-badge)](https://github.com/vuelto-org/license)
[![CI Check](https://img.shields.io/github/actions/workflow/status/vuelto-org/vuelto/builds.yml?style=for-the-badge)](https://github.com/vuelto-org/vuelto/actions/workflows/builds.yml)
[![Lines of code](https://www.aschey.tech/tokei/github/vuelto-org/vuelto?style=for-the-badge)](https://github.com/vuelto-org/vuelto)
[![Powered By](https://img.shields.io/badge/powered_by-GL_3.3-blue?style=for-the-badge)](https://www.opengl.org/Documentation/Specs.html)
[![Made in Ukraine](https://img.shields.io/badge/made_in-ukraine-ffd700.svg?labelColor=0057b7&style=for-the-badge)](https://beua.today)

</div>

Vuelto is an open-source, fast, simple and lightweight game engine, based on Golang and OpenGL. Designed with simplicity and speed in mind, while still staying relatively lightweight. It can be deployed on almost all major platforms, including Linux, MacOS, Windows and Web.

> [!NOTE]
> While Vuelto has a stable version, it's pretty much experimental and educational software. Want something rock solid? Try [Ebitengine](https://github.com/hajimehoshi/ebiten)!

## ✨ Features

- 🌍 Cross Platform
- 🛠️ Open-Source
- 📚 Easy to learn
- 🚀 Pure Go (no CGo required)

## 📦 Installation

### 📋 Requirements

You need to have the following installed on your system:

- 🔧 A Go compiler (Go 1.23 and above)
- 🪟 On Linux, Xorg/Wayland development packages

For an installation guide, [head over here](https://vuelto.pp.ua/install/).

### 🐹 Go package

You can get the latest Go package by running this command:

```sh
go get vuelto.pp.ua@latest
```

## 🖼️ Vuelto example

```go
package main

import (
 "log"

 vuelto "vuelto.pp.ua/pkg"
)

func main() {
 w, err := vuelto.NewWindow("Image Example - Vuelto", 800, 600, false, false)
 if err != nil {
  log.Fatal(err)
 }
 ren := w.NewRenderer2D()

 image, err := ren.LoadImage("test/image.png", 0, 0, 0.5, 0.5, nil)
 if err != nil {
  log.Fatal(err)
 }

 for !w.Close() {
  ren.ClearColor([4]int{35, 40, 55, 255})
  if err := image.Draw(); err != nil {
   log.Fatal(err)
  }
  w.Refresh()
 }
}
```

## 🖥️ Platform support

Vuelto has built-in deployment support for the following platforms:

| Platform | Status | Version |
| :---- | :---- | :---- |
| Windows | ✅ | v1.0 |
| macOS (Darwin) | ✅ | v1.0 |
| Linux | ✅ | v1.0 |
| Web | ✅ | v1.1 |

## 📖 Docs

You can check out Vuelto's documentation at [Vuelto's website](https://vuelto.pp.ua/docs/).

> [!TIP]
> In case a part documentation is missing something or there is something wrong, use the [GoDoc](https://pkg.go.dev/vuelto.pp.ua) page for API documentation. Use the [examples](https://github.com/vuelto-org/vuelto/tree/stable/examples) directory for usage examples.

### 🛣️ Roadmap

Our roadmap is available on our [website](https://vuelto.pp.ua/roadmap/).

### 🤝 Contributing

Are you looking to contribute? Please see our [Contributing Guide](https://vuelto.pp.ua/about/contributing/) for details.
## 🛡️ Support & Security

### 🐛 Issues

See [Issues](https://github.com/vuelto-org/vuelto/issues) page for current bugs and feature requests. In case you find any bug or have a suggestion, please open up an issue!

#### 🔒 Security Issues

If you find a security vulnerability, please follow the instructions in the [Security Policy](https://vuelto.pp.ua/about/security/) to safely report it.

### 🔐 License

Vuelto is licensed under the [VL-Cv1.1 License](https://vuelto.pp.ua/about/license/). Any PRs that will change the license won't be accepted.

> [!NOTE]
> Vuelto was archived between Jul 26 2025 and Nov 12 2026. For this reason, everything pre November 12 2026 is now open MIT code, following VL-Cv1.1. Everything past November 12 2026 is back to the standard license guidelines.

### 📖 Guidelines

We’re excited to have you here! To ensure a welcoming and productive environment, we kindly ask you to follow our **Guidelines**. Please take a moment to review the following:

- **[Contributing](https://vuelto.pp.ua/about/contributing/)**: Learn how to make meaningful contributions to our project.
- **[Code of Conduct](https://vuelto.pp.ua/about/coc/)**: Understand the principles that foster a respectful and inclusive community.

### 🌐 Community
We have a [discord server](https://vuelto.pp.ua/discord)!

### 🙌 Thanks To

A special thanks to:

- **Dimkauzh** for the initial idea and development.
- **ZakaMakesStuff** for the great improvements on top of vuelto.

Also a big shout-out to our homies at [**Sokora**](https://sokora.org)!

Without the help of these people, Vuelto wouldn't be where it is today. Your support has helped make Vuelto even better! 🤝 

---

<h4 align="center">Made with ❤️ by the Vuelto Team </h4>
