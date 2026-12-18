---
title: "Installation"
description: "Install gtasks via Homebrew, curl, go install, or manual binary download. Available for macOS, Linux, and Windows."
draft: false
weight: 2
sitemap:
  priority: 0.8
---


## Homebrew (recommended)

```bash
brew tap BRO3886/tap
brew install gtasks
```

## macOS / Linux

```bash
curl -fsSL https://gtasks.sidv.dev/install | bash
```

Installs the latest release to `~/.local/bin`. To install elsewhere:

```bash
INSTALL_DIR=/usr/local/bin curl -fsSL https://gtasks.sidv.dev/install | bash
```

## Manual install

1. Download the tarball for your platform from [GitHub Releases](https://github.com/BRO3886/gtasks/releases)
   (e.g. `gtasks_mac_arm64_vX.Y.Z.tar.gz`)
2. Extract and move to a directory in your `PATH`:

   ```bash
   tar -xzf gtasks_*.tar.gz
   mv gtasks ~/.local/bin/   # or /usr/local/bin/
   ```

   **Windows**: extract the `.tar.gz`, move `gtasks.exe` to a folder in your PATH
3. Verify: `gtasks --version`

## Go install

If you have [Go](https://golang.org/) installed:

```bash
go install github.com/BRO3886/gtasks@latest
```

## Portage (Gentoo)

For Gentoo and other Portage-based systems, the [vitaly-zdanevich-overlay](https://github.com/vitaly-zdanevich/gentoo-overlay) repository packages `gtasks`. With `app-eselect/eselect-repository` installed:

```bash
eselect repository enable vitaly-zdanevich-overlay
emaint sync --repo vitaly-zdanevich-overlay
emerge --ask app-misc/gtasks-bin
```

Without `eselect-repository`, add the repository to `/etc/portage/repos.conf` as shown in its [README](https://github.com/vitaly-zdanevich/gentoo-overlay#add-the-overlay).

`app-misc/gtasks-bin` installs the prebuilt binary from the GitHub release, `app-misc/gtasks` builds the release from source, and `=app-misc/gtasks-9999` builds the `master` branch (all install bash, zsh, and fish completions). The overlay is updated by hand, so it can lag behind the GitHub release. Update the installed package with `emerge --update` rather than the install script.
