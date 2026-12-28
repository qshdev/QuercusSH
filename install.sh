#!/bin/sh

set -e

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
	printf '\033[33mGo is not installed\033[0m.\n'
	printf '\033[32mInstalling go\033[0m. . .\n'
	if [ -n "$TERMUX_VERSION" ]; then #android: no sudo here
		pkg install -y golang >/dev/null

	elif command -v dnf >/dev/null 2>&1; then
   		sudo dnf install -y golang >/dev/null

	elif command -v apt >/dev/null 2>&1; then
		sudo apt update -qq >/dev/null
		sudo apt install -y golang-go >/dev/null

	elif command -v pacman >/dev/null 2>&1; then
		sudo pacman -Sy --noconfirm go >/dev/null

	elif command -v brew >/dev/null 2>&1; then
		brew install go >/dev/null

	else
		printf '\033[31mError\033[0m: Unsupported package manager. Follow these steps:\n .- Install Go manually with your package manager.\n .- Run the manually apart in the github README.'
		exit 1
	fi
fi

printf '\033[33mCompiling\033[0m. . .\n'
mkdir -p "$HOME/.local/bin"
if ! go build -o "$HOME/.local/bin/qsh" ./Source; then
	printf '\033[31mError\033[0m: go build failed.\n'
	exit 1
fi

printf '\033[32mSuccess\033[0m!\n'
printf 'Welcome to Quercus. \033[34m%s\033[0m\n' "$("$HOME/.local/bin/qsh" --version)"
printf 'Type \033[33mhelp\033[0m to see available built-in commands.\n'
printf 'Type \033[32mqsh\033[0m in your terminal to start the shell.\n'
printf '\033[33mNote\033[0m: Customize the shell by typing editconfig in qsh.\n'
case ":$PATH:" in
	*":$HOME/.local/bin:"*) ;;
	*) printf '\033[33mWarn\033[0m: %s is not in your PATH, add it to use qsh from anywhere.\n' "$HOME/.local/bin" ;;
esac
printf '\033[34mEnjoy!\033[0m :)\n'
"$HOME/.local/bin/qsh"
