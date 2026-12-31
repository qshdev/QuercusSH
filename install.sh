#!/bin/sh

set -e

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
	printf '\033[33mGo is not installed\033[0m.\n'
	printf '\033[32mInstalling go\033[0m. . .\n'
	if [ -n "$TERMUX_VERSION" ]; then #android has no sudo
		pkg install -y golang >/dev/null

	elif command -v dnf >/dev/null 2>&1; then
   		sudo dnf install -y golang >/dev/null

	elif command -v apt >/dev/null 2>&1; then
		sudo apt update -qq >/dev/null
		sudo apt install -y golang-go >/dev/null

	elif command -v pacman >/dev/null 2>&1; then
		sudo pacman -S --needed --noconfirm go >/dev/null

	elif command -v zypper >/dev/null 2>&1; then
		sudo zypper --non-interactive install go >/dev/null

	elif command -v apk >/dev/null 2>&1; then
		sudo apk add go >/dev/null

	elif command -v brew >/dev/null 2>&1; then
		brew install go >/dev/null

	else
		printf '\033[31mError\033[0m: Unsupported package manager. Follow these steps:\n .- Install Go manually with your package manager.\n .- Run the manually apart in the github README.'
		exit 1
	fi
fi

printf '\033[33mCompiling\033[0m. . .\n'
if ! ./build.sh; then
	printf '\033[31mError\033[0m: build failed.\n'
	exit 1
fi

printf '\033[32mSuccess\033[0m!\n'
printf 'Welcome to Quercus. \033[34m%s\033[0m\n' "$(bin/qsh --version)"
printf 'Type \033[33mhelp\033[0m to see available built-in commands.\n'
printf 'Type \033[32mqsh\033[0m in your terminal to start the shell.\n'
printf '\033[33mNote\033[0m: Customize the shell by typing editconfig in qsh.\n'
printf '\033[34mEnjoy!\033[0m :)\n'

bin/qsh #it installs itself
