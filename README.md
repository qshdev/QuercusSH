# QuercusSH | QSH

<img width="120" height="120" alt="logo" src="https://github.com/user-attachments/assets/1c67064d-dfbe-4786-8a58-246c7cae3014" />

### Welcome!

Hello everyone! welcome to *Quercus*, my command-line for Linux, macOS & Android, made simple, for simple users, enjoy the UX!

## Install

**Remember** you can download the precompiled bin for your system in Releases.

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

### Requirements

- git
- Go 1.23 or newer (the installer gets it for you)
- 64 bits architecture (Linux & Windows support 32 bits)
- Linux / macOS / Android / Windows
- Supported package managers:
  - apt
  - dnf
  - pacman
  - brew

## info

*Quercus* give you a friendly, and basic experience, Quercus is perfect if you are a beginner in this world of terminals.
*Quercus* includes standar Unix built-in commands, plus some extras and editor helpers. Type **help** inside qsh to see the full list.

### Extras

- Up & down arrows for history, left & right to move in the line.
- Your own aliases: type `editconfig` and add `"aliases": {"ll": "ls -la"}`.
- If a command fails, its number is in the prompt: `[~] 1 λ`.
- `~`, `$VAR`, `$(command)` and `*.txt` work in built-in commands too.
- `cd -` goes to the last directory, `export NAME=value` creates a variable.
- `&&`, `||`, `;`, `|` and `>` work like in other shells.
- **Ctrl+C** stops the running program, **Ctrl+D** closes qsh.
- `qsh -c "command"` runs one command.

Type *help* to see more info about the *built-in* commands in Quercus, remember also you can type system commands.
 
**DO NOT** type chsh -s qsh in your shell, why?: qsh isn't able to be your start shell for the moment.
