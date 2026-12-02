# Portable Pi Harness

The most reliable way to install the Pi Harness.

- Self contained Nodejs (no conflicts with global node / node version managers)
- Single binary

# Install

1. Download and extract the archive from the releases to your computer

```bash
# Linux and MacOS: run the line for your platform, then add the folder to your PATH

# Linux AMD64
mkdir -p "$HOME/.local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-linux-amd64.tar.gz | tar -xvzf - -C "$HOME/.local/pi"

# Linux ARM64
mkdir -p "$HOME/.local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-linux-arm64.tar.gz | tar -xvzf - -C "$HOME/.local/pi"

# MacOS ARM64 (Apple Silicon)
mkdir -p "$HOME/.local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-macos-arm64.tar.gz | tar -xvzf - -C "$HOME/.local/pi"

# MacOS AMD64 (Intel)
mkdir -p "$HOME/.local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-macos-amd64.tar.gz | tar -xvzf - -C "$HOME/.local/pi"

# Add it to your PATH (add this line to your ~/.bashrc or ~/.zshrc to keep it in new terminals)
export PATH="$HOME/.local/pi:$PATH"

# Run it
pi

# Upgrade it
pi update
```

# Install (Windows)

```powershell
# Windows (modern windows comes with "curl" and "tar")
$dir = "$HOME\.local\pi"
New-Item -ItemType Directory -Force $dir | Out-Null

# Windows AMD64
curl.exe -L -o "$env:TEMP\pi.tar.gz" https://github.com/alshlabs/pi-portable/releases/latest/download/pi-windows-amd64.tar.gz

# Windows ARM64
curl.exe -L -o "$env:TEMP\pi.tar.gz" https://github.com/alshlabs/pi-portable/releases/latest/download/pi-windows-arm64.tar.gz

tar -xvzf "$env:TEMP\pi.tar.gz" -C $dir
Remove-Item "$env:TEMP\pi.tar.gz"

# Add it to your PATH (for this terminal, and for new terminals)
$env:Path += ";$dir"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (";$userPath;" -notlike "*;$dir;*") { [Environment]::SetEnvironmentVariable("Path", "$userPath;$dir", "User") }

# Run it
pi

# Upgrade it
pi update
```

# Uninstall

Everything is installed in `$HOME/.local/pi` (other than user config).

Uninstalling requires simply deleting the folder, and removing it from your `PATH`.

```bash
# Linux and MacOS
rm -rf "$HOME/.local/pi"

# Windows (PowerShell)
Remove-Item -Recurse -Force "$HOME\.local\pi"
```

# Install (Multi-User)

You may have multiple users on your system and want them to have access to the same `pi` instance.


```bash
# Linux AMD64
sudo mkdir -p "/usr/local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-linux-amd64.tar.gz | sudo tar -xvzf - -C "/usr/local/pi" && \
sudo ln -sf "/usr/local/pi/pi" "/usr/local/bin/pi"

# Linux ARM64
sudo mkdir -p "/usr/local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-linux-arm64.tar.gz | sudo tar -xvzf - -C "/usr/local/pi" && \
sudo ln -sf "/usr/local/pi/pi" "/usr/local/bin/pi"

# MacOS ARM64 (Apple Silicon)
sudo mkdir -p "/usr/local/bin" && \
sudo mkdir -p "/usr/local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-macos-arm64.tar.gz | sudo tar -xvzf - -C "/usr/local/pi" && \
sudo ln -sf "/usr/local/pi/pi" "/usr/local/bin/pi"

# MacOS AMD64 (Intel)
sudo mkdir -p "/usr/local/bin" && \
sudo mkdir -p "/usr/local/pi" && \
curl -L --url https://github.com/alshlabs/pi-portable/releases/latest/download/pi-macos-amd64.tar.gz | sudo tar -xvzf - -C "/usr/local/pi" && \
sudo ln -sf "/usr/local/pi/pi" "/usr/local/bin/pi"

# Set up Node.js and Pi in /usr/local/pi/pi_home (the first start must run as root, as users can't write there)
sudo pi --version

# Run it (any user)
pi

# Upgrade it (as root)
sudo pi update
```
