$ErrorActionPreference = "Stop"

Set-Location $PSScriptRoot

$ESC = [char]27
$RED = "${ESC}[31m"
$GREEN = "${ESC}[32m"
$YELLOW = "${ESC}[33m"
$BLUE = "${ESC}[34m"
$MAGENTA = "${ESC}[35m"
$RESET = "${ESC}[0m"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
	Write-Host "${YELLOW}Go is not installed${RESET}."
	Write-Host "${GREEN}Installing go${RESET}. . ."

	if (Get-Command winget -ErrorAction SilentlyContinue) {
		winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements *> $null

	} elseif (Get-Command choco -ErrorAction SilentlyContinue) {
		choco install golang -y *> $null

	} elseif (Get-Command scoop -ErrorAction SilentlyContinue) {
		scoop install go *> $null

	} else {
		Write-Host "${RED}Error${RESET}: Unsupported package manager. Follow these steps:`n .- Install Go manually with your package manager.`n .- Run the manually apart in the github README."
		exit 1
	}

	$env:Path = [Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [Environment]::GetEnvironmentVariable("Path", "User")

	if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
		Write-Host "${RED}Error${RESET}: Go installed but not found in PATH. Restart PowerShell and run install.ps1 again."
		exit 1
	}
}

$binDir = "$HOME\.local\bin"

Write-Host "${YELLOW}Making dirs${RESET}. . ."
New-Item -ItemType Directory -Force -Path $binDir | Out-Null

Write-Host "All files ${GREEN}done${RESET}."
Write-Host "${YELLOW}Compiling${RESET}. . ."

go build -trimpath -o "$binDir\qsh.exe" .\Source
if ($LASTEXITCODE -ne 0) {
	Write-Host "${RED}Error${RESET}: go build failed."
	exit 1
}

Write-Host "${GREEN}Success${RESET}!"
$version = & "$binDir\qsh.exe" --version
Write-Host "Welcome to Quercus. ${BLUE}$version${RESET}"
Write-Host "Type ${YELLOW}help${RESET} to see available built-in commands."
Write-Host "Type ${GREEN}qsh${RESET} in your terminal to start the shell."
Write-Host "${YELLOW}Note${RESET}: Customize the shell by typing editconfig in qsh."

if (($env:Path -split ";") -notcontains $binDir) {
	Write-Host "${YELLOW}Warn${RESET}: $binDir is not in your PATH, add it to use qsh from anywhere:"
	Write-Host "  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';$binDir', 'User')"
}

Write-Host "${YELLOW}Note${RESET}: To open qsh every time, add a profile in Windows Terminal with this command:"
Write-Host "  $binDir\qsh.exe"
Write-Host "${BLUE}Enjoy!${RESET} :)"

& "$binDir\qsh.exe"
