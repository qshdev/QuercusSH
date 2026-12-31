# QuercusSH | QSH

<img width="120" height="120" alt="logo" src="https://github.com/user-attachments/assets/1c67064d-dfbe-4786-8a58-246c7cae3014" />

### Welcome!

Hello everyone! welcome to *Quercus*, my command-line for Linux, macOS & Android, made simple, for simple users, enjoy the UX!

## Install

**Remember** you can download the precompiled bin for your system in Releases. Open it & it installs itself in **~/.local/bin**, open a newer one to update.
*Quercus* also looks for a new version once a day & asks you before updating (it needs **curl**), your config stays the same.

```bash
chmod +x qsh-linux-amd64
./qsh-linux-amd64
```

macOS | Linux | Android :

```bash
git clone https://github.com/qshdev/QuercusSH
cd QuercusSH
./install.sh
```
In windows Powershell :

```powershell
git clone https://github.com/qshdev/QuercusSH
cd QuercusSH
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

### Compile it

```bash
./build.sh            # makes bin/qsh
go build ./Source     # only Go, works for every system
```

*Quercus* is written in Go, with a bit of Rust & C. *build.sh* puts all in one binary. Without a Rust or C compiler it uses only Go.
**thanks** to these libs:

- [mvdan/sh](https://github.com/mvdan/sh) reads the commands
- [pflag](https://github.com/spf13/pflag) reads the options of **qsh**
- [go-strftime](https://github.com/ncruces/go-strftime) writes the dates
- [x/term](https://pkg.go.dev/golang.org/x/term) & [x/sys](https://pkg.go.dev/golang.org/x/sys) talk with your terminal & system
- [x/mod](https://pkg.go.dev/golang.org/x/mod) compares the versions

### Requirements

- curl -- for auto-updates
- Your favorite editor (nvim, vim, nano...)
- git
- Go 1.23 or newer (the installer gets it for you)
- Optional: Rust & a C compiler, for the parts in Rust & C
- 64 bits architecture (Linux & Windows support 32 bits)
- Linux / macOS / Android / Windows
- Supported package managers:
  - apt
  - dnf
  - pacman
  - zypper
  - apk
  - brew

## info

*Quercus* give you a friendly, and basic experience, Quercus is perfect if you are a beginner in this world of terminals.
*Quercus* includes standar Unix built-in commands, plus some extras and editor helpers. Type **help** inside qsh to see the full list.
Type *help* to see info about the *built-in* commands in Quercus, remember also you can type system commands. 

### Keys functions :D

- **Tab** completes commands, files & folders
- **Tab** again or the arrows choose one & **enter** takes it
- **Fn & Left** goes to the start of the line
- **Fn & Right** goes to the end of the line
- **Up** & **Down** move in your history

### + Funcs :>

Type **extend** , write your commands and type **run**. You can also end a line with **\\**

#### example:
```bash
[~] λ extend <- more lines!
 > git clone https://github.com/qshdev/QuercusSH <- blah.
 > cd QuercusSH <- blah..
 > ./install.sh <- blah...
 > run <- execute final
```

*sh* shell runs it and nothing is saved, it lives only in the RAM. Ctrl+C forgets it :).

### Use it as your login shell

Linux | macOS :

```bash
echo "$HOME/.local/bin/qsh" | sudo tee -a /etc/shells
chsh -s "$HOME/.local/bin/qsh"
```

Android :

```bash
chsh -s qsh
```

In windows, add a profile in Windows Terminal with the path of **qsh.exe**.

Open your terminal again and enjoy. *Quercus* reads **/etc/profile** & **~/.profile**, put your variables there.
To go back, type **chsh -s** with your old shell, like **/bin/bash**/**bash**
