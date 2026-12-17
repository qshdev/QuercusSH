#!/bin/sh

set -e

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
	printf '\033[33mGo is not installed\033[0m.\n'
	printf '\033[32mInstalling go\033[0m. . .\n'
	if command -v dnf >/dev/null 2>&1; then
   		sudo dnf install -y golang >/dev/null 2>&1

	elif command -v apt >/dev/null 2>&1; then
		sudo apt update -qq >/dev/null 2>&1
		sudo apt install -y golang-go >/dev/null 2>&1

	elif command -v pacman >/dev/null 2>&1; then
		sudo pacman -Sy --noconfirm go >/dev/null 2>&1

	elif command -v brew >/dev/null 2>&1; then
		brew install go >/dev/null 2>&1

	else
		printf '\033[31mError\033[0m: Unsupported package manager. Follow these steps:\n .- Install Go manually with your package manager.\n .- Run the manually apart in the github README.'
		exit 1
	fi
fi

printf '\033[33mMaking dirs\033[0m. . .\n'
mkdir -p "$HOME/.config/qsh"
mkdir -p "$HOME/.local/bin"
printf '\033[35mAdding json config\033[0m.\n'
cp Source/quercus.json "$HOME/.config/qsh/quercus.json"
printf 'All files \033[32mdone\033[0m.'
printf '\033[33mCompiling\033[0m. . .\n'

if ! go build -o "$HOME/.local/bin/qsh" ./Source; then
	printf '\033[31mError\033[0m: go build failed.\n'
	exit 1
fi

go build -o "$HOME/.local/bin/qsh" ./Source >/dev/null 2>&1
printf '\033[32mSuccess\033[0m!\n'
printf 'Welcome to Quercus. \033[34mv: 0.2.1\033[0m\n'
printf 'Type \033[33mhelp\033[0m to see available built-in commands.\n'
printf 'Type \033[32mqsh\033[0m in your terminal to start the shell.\n'
printf '\033[33mNote\033[0m: Customize the shell by editing:\n'
printf ' - \033[34m%s~/.config/qsh/quercus.json\033[0m\n'
printf '\033[34mEnjoy!\033[0m :)\n'
"$HOME/.local/bin/qsh"
