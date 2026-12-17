<table>
  <tr>
    <td width="80%" valign="middle">
      <h1>Quercus Shell -- QSH</h1>
    </td>
    <td width="20%" align="center" valign="middle">
      <img src="docs/media/logo.png" width="100" alt="QSH Logo">
    </td>
  </tr>
</table>

### Welcome!

Hello everyone!, welcome to *Quercus*, my command-line for Linux, MacOs & Android(*Termux*), made simple, for simple users, enjoy the UX!

## Install

**Remember** you can download the bin from QuercusSH/bin/OS/ARCH/qsh if your device is compatible.

```bash
git clone https://github.com/qshdev/QuercusSH
cd qsh
./install.sh
```
OR manually:

```bash
git clone https://github.com/qshdev/QuercusSH
cd QuercusSH
mkdir -p "$HOME/.config/qsh" "$HOME/.local/bin/"
cp Source/quercus.json "$HOME/.config/qsh/quercus.json"
cd "bin/<OS>/<ARCH>" # OS = your system (darwin=macos,linux(ubuntu,debian,arch,fedora,etc),android), ARCH = your architecture (amd64 / arm64)
install -m 755 "bin/<OS>/<ARCH>/qsh" "$HOME/.local/bin/qsh" # Replace OS and ARCH too
"$HOME/.local/bin/qsh"
```
### Requirements
- 64 bits architecture (linux support 32 bits)
- Linux / MacOs / Android(Termux)
- Supported package managers:
  - apt
  - dnf
  - pacman
  - brew

## info

*Quercus* give you a friendly, and basic experience, Quercus is perfect if you are a begginer in this world of terminals.
**built-in** command list:

 - *backdir*
 - *cat*
 - *cd*
 - *clear*
 - *date*
 - *echo*
 - *exe*
 - *history*
 - *help*
 - *hi*
 - *ls*
 - *mkdir*
 - *mod*
 - *pwd*
 - *rm*
 - *rnum*
 - *showinfo*
 - *time*
 - *whoami*

Type *help* to see more info about the *built-in* commands in Quercus, remember also you can type system commands.
 
**DO NOT** type chsh -s qsh in your shell, why?: qsh isn't able to be your start shell for the moment.
