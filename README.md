 <div align="center">
  <h1>runstash</h1>
  <h3>A simple CLI for organizing and executing your personal scripts.</h3>
  <p>
    <b>runstash</b> lets you keep reusable scripts in one directory and execute them from anywhere. Organize scripts into nested folders and run them using short, memorable commands.
  </p>
</div>

<br>

> [!IMPORTANT]
> I built this project for my personal usecase. And I'm not taking PRs for now. Please fork it if you want to modify anything for yourself. _(The project is under [GNU General Public License v3.0 only](LICENSE) license)._

<br>

## Features

- Execute scripts from anywhere without remembering their full paths
- Organize scripts into directories with unlimited nesting
- Run scripts using their filename, with or without an extension
- Forward arguments directly to scripts
- Configurable script directory through a TOML configuration file
- Automatic configuration file creation with sensible defaults
- Shell completions for Bash, Zsh, Fish, and PowerShell
- Man page generation
- Cross-platform builds for Linux, macOS, Windows, and Android/Termux
- No daemon, background service, or runtime dependencies

## Install

### Prebuilt binaries

Grab the appropriate binary for your platform from the [releases page](https://github.com/SmileLulz/runstash/releases).

**Linux**

```bash
# Example: x86_64
chmod +x runstash-*-linux-amd64
sudo install -Dm755 runstash-*-linux-amd64 /usr/local/bin/runstash
```

**macOS**

```bash
# Apple Silicon
chmod +x runstash-*-darwin-arm64
sudo install -Dm755 runstash-*-darwin-arm64 /usr/local/bin/runstash

# Intel
chmod +x runstash-*-darwin-amd64
sudo install -Dm755 runstash-*-darwin-amd64 /usr/local/bin/runstash
```

**Windows (PowerShell)**

```powershell
# Move the executable to a directory included in PATH
New-Item -ItemType Directory -Force "$HOME\bin"
Move-Item .\runstash-*-windows-amd64.exe "$HOME\bin\runstash.exe"
```

Make sure `$HOME\bin` is included in your Windows PATH.

**Termux (Android)**

```bash
chmod +x runstash-*-android-arm64
install -Dm755 runstash-*-android-arm64 "$PREFIX/bin/runstash"
```

### Arch Linux

```bash
# Clone the project
git clone https://github.com/SmileLulz/runstash
cd runstash

# Build and install
./build.sh arch
sudo pacman -U dist/runstash-*.pkg.tar.zst
```

The package is built from your current working tree.

### Debian / Ubuntu

```bash
git clone https://github.com/SmileLulz/runstash
cd runstash

# Build and install
./build.sh deb
sudo dpkg -i dist/runstash_*.deb
```

### Fedora / RHEL

```bash
git clone https://github.com/SmileLulz/runstash
cd runstash

# Build and install
./build.sh rpm
sudo dnf install dist/runstash-*.rpm
```

### From source

Requires Go.

```bash
git clone https://github.com/SmileLulz/runstash
cd runstash

./build.sh go

# Binary: ./runstash
```

### Termux (build from source)

```bash
pkg install golang git

git clone https://github.com/SmileLulz/runstash
cd runstash

bash build.sh go

install -Dm755 runstash "$PREFIX/bin/runstash"
```

## Usage

Runstash uses positional arguments to identify a script.

```bash
runstash <script>
runstash <directory> <script>
runstash <directory> <nested-directory> <script>
```

For example, with this script directory:

```
scripts/
├── backup.sh
├── cleanup.sh
├── git/
│   ├── backup.sh
│   └── linux/
│       ├── status.sh
│       └── update.sh
├── docker/
│   └── containers/
│       └── cleanup.sh
└── development/
    └── games/
        └── minecraft/
            └── launch.sh
```

Run root-level scripts:

```bash
runstash backup
runstash cleanup
```

Run scripts inside directories:

```bash
runstash git backup
runstash git linux status
runstash git linux update
```

Run deeply nested scripts:

```bash
runstash docker containers cleanup

runstash development games minecraft launch
```

Directory nesting is unlimited.

### Script names

File extensions are optional when the script name resolves unambiguously.

```bash
runstash backup
runstash backup.sh
runstash git linux status
```

An exact filename takes precedence over extensionless matching.

If multiple files share the same base name, specify the extension to avoid ambiguity.

For example, if both `backup.sh` and `backup.py` exist:

```bash
runstash backup.sh
runstash backup.py
```

### Passing arguments to scripts

Use `--` to separate the script path from its arguments.

```bash
runstash backup -- --force --verbose

runstash git linux update -- --all

runstash docker containers cleanup -- --dry-run
```

Everything after the separator is forwarded to the script.

The script's standard input, output, and error streams are inherited from Runstash. Its exit code is also propagated to the calling shell.

### Script requirements

On Unix-like systems, scripts must have executable permissions and a valid shebang.

For example:

```bash
#!/usr/bin/env bash

set -euo pipefail

echo "Hello from Runstash!"
```

Save the file as `hello.sh` and make it executable:

```bash
chmod +x hello.sh
```

Other interpreted languages work the same way:

```python
#!/usr/bin/env python3

print("Hello from Runstash!")
```

Run:

```bash
runstash hello
```

Runstash executes scripts directly rather than passing them through an automatically selected shell.

On Windows, use native executables supported by the operating system. Batch and PowerShell interpreter dispatch is not currently implemented.

## Configuration

Runstash uses a TOML configuration file.

Configuration locations:

- `$XDG_CONFIG_HOME/runstash/config.toml` when `XDG_CONFIG_HOME` is set.
- `~/.config/runstash/config.toml` on Linux, macOS, and Termux by default.
- `%APPDATA%\runstash\config.toml` on Windows.

On the first Runstash invocation, Runstash creates a default configuration file and scripts directory if they do not already exist. This also happens when using help, version, and other commands.

The default scripts directory is:

```
<configuration-directory>/scripts
```

On a typical Linux installation:

```
~/.config/runstash/
├── config.toml
└── scripts/
```

Create the scripts directory:

```bash
mkdir -p ~/.config/runstash/scripts
```

### Configuration file

```toml
# Runstash configuration

# Directory containing your scripts.
# Supports ~ expansion.
scripts_folder = "~/.config/runstash/scripts"
```

You can use a custom directory:

```toml
scripts_folder = "~/my-scripts"
```

Relative paths are resolved relative to the configuration file's directory.

Runstash does not overwrite an existing configuration file. A malformed TOML file or an unknown configuration key produces an error instead of silently falling back to defaults.

To restore the default configuration, remove `config.toml`. Runstash will recreate it on the next script invocation.

## Commands

| Command                         | Description                           |
| ------------------------------- | ------------------------------------- |
| `runstash <script>`             | Execute a root-level script           |
| `runstash <dir> <script>`       | Execute a script inside a directory   |
| `runstash <path-components...>` | Execute a script at any nesting depth |
| `runstash version`              | Display version and build information |
| `runstash --version`            | Display version                       |
| `runstash completion <shell>`   | Generate shell completions            |
| `runstash man [directory]`      | Generate manual pages                 |
| `runstash --help`               | Display help                          |

### Shell completions

Runstash supports completion generation for:

```bash
runstash completion bash
runstash completion zsh
runstash completion fish
runstash completion powershell
```

For example, on Bash:

```bash
runstash completion bash \
    | sudo tee /usr/share/bash-completion/completions/runstash >/dev/null
```

For Zsh:

```bash
runstash completion zsh \
    | sudo tee /usr/share/zsh/site-functions/_runstash >/dev/null
```

For Fish:

```bash
runstash completion fish \
    | sudo tee /usr/share/fish/vendor_completions.d/runstash.fish >/dev/null
```

Restart your shell or reload its completion configuration after installation.

### Manual pages

Generate manual pages:

```bash
runstash man
```

By default, they are generated in `./man`.

Specify a different output directory:

```bash
runstash man ./documentation/man
```

## Building

Requires Go and Git.

```bash
./build.sh go        # Native binary
./build.sh test      # Go unit tests
./build.sh cross     # All supported cross-compilation targets
./build.sh linux     # Linux targets
./build.sh darwin    # macOS targets
./build.sh windows   # Windows targets
./build.sh termux    # Android/Termux (android/arm64)
./build.sh arch      # Arch Linux package
./build.sh deb       # Debian package
./build.sh rpm       # RPM package
```

On Windows, use:

```bat
build.bat go
build.bat cross
```

The build output is placed in the project root for native builds and `./dist` for cross-compilation and packages.

Cross-compilation targets:

```
linux/{amd64,arm64,arm,riscv64}
darwin/{amd64,arm64}
windows/{amd64,arm64}
android/arm64
```

Cross-compiled binaries use `CGO_ENABLED=0`.

Package builds use the current project working tree. They do not download the project source from GitHub or require a release tag.

## Testing

```bash
./test.sh                 # Linux / macOS
./build.sh test           # Go unit tests
./test-on-termux.sh       # Termux
test.bat                  # Windows
```

Additional checks:

```bash
go test ./...
go test -race ./...
go vet ./...
```

The integration test script uses an isolated temporary home and configuration directory so your actual Runstash configuration is not modified.

Set `KEEP=1` to retain the temporary test directory for inspection:

```bash
KEEP=1 ./test.sh
```

## Cleaning

Remove generated binaries, packages, manual pages, and build artifacts:

```bash
./clean.sh
```

Windows:

```bat
clean.bat
```

## License

See [GNU General Public License v3.0 only](LICENSE).
