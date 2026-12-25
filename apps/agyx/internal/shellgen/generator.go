package shellgen

import (
	"fmt"
	"strings"
)

// GenerateZsh produces the complete shell initialization script for Zsh / Bash.
func GenerateZsh() string {
	var b strings.Builder

	b.WriteString("# =============================================================================\n")
	b.WriteString("#  AGYX UNIFIED DEVELOPER SUITE — SHELL INITIALIZATION (ZSH / BASH)\n")
	b.WriteString("#  Auto-generated from Go Single Source of Truth (catalog.go)\n")
	b.WriteString("#  Web-migrated modules (Apps, Git, Docker, Ollama/MCP, Mobile, Review):\n")
	b.WriteString("#  DevTools Studio -> http://127.0.0.1:3200\n")
	b.WriteString("# =============================================================================\n\n")

	// Ensure ~/.local/bin is in PATH
	b.WriteString(`if [ -d "$HOME/.local/bin" ] && [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then
    export PATH="$HOME/.local/bin:$PATH"
fi

`)

	// Clean collisions before declaring functions
	b.WriteString("unalias proj dclean clh sln-add dkstac dkrmac gcmt gmergeu open-file view-file head-file tail-file find-file grep-file ip-info theme 2>/dev/null || true\n\n")

	// Suite Native Binaries
	b.WriteString("# --- Native AGYX Suite Binaries ---\n")
	for _, app := range GetSuiteApps() {
		b.WriteString(fmt.Sprintf("alias %s=\"$HOME/.local/bin/%s\"\n", app, app))
	}
	b.WriteString("\n")

	// Catalog Aliases
	b.WriteString("# --- Catalog Aliases ---\n")
	catalog := GetCatalog()
	for _, item := range catalog {
		switch item.Type {
		case SuiteApp:
			if len(item.Args) > 0 {
				b.WriteString(fmt.Sprintf("alias %s=\"$HOME/.local/bin/%s %s\"\n", item.Name, item.Target, strings.Join(item.Args, " ")))
			} else {
				b.WriteString(fmt.Sprintf("alias %s=\"$HOME/.local/bin/%s\"\n", item.Name, item.Target))
			}
		case ExternalCli:
			if len(item.Args) > 0 {
				b.WriteString(fmt.Sprintf("alias %s=\"%s %s\"\n", item.Name, item.Target, strings.Join(item.Args, " ")))
			} else {
				b.WriteString(fmt.Sprintf("alias %s=\"%s\"\n", item.Name, item.Target))
			}
		case AliasMapping:
			b.WriteString(fmt.Sprintf("alias %s=\"%s\"\n", item.Name, item.Target))
		}
	}
	b.WriteString("\n")

	// Functions (Shell State Mutators)
	b.WriteString(`# --- Shell Functions & State Mutators ---
proj() {
    local base_dir="$HOME/projects"
    if [ $# -eq 0 ]; then
        echo -e "\033[36m📂 Workspaces in $base_dir (Web Hub: http://127.0.0.1:3200/apps):\033[0m"
        local i=1
        for d in "$base_dir"/*; do
            if [ -d "$d" ]; then
                echo -e "  \033[33m[$i]\033[0m \033[32m$(basename "$d")\033[0m \033[90m($d)\033[0m"
                ((i++))
            fi
        done
        return 0
    fi

    local query="$1"
    local matches=()
    for d in "$base_dir"/*; do
        if [ -d "$d" ]; then
            local bname=$(basename "$d")
            if [[ "${bname:l}" =~ "${query:l}" ]]; then
                matches+=("$d")
            fi
        fi
    done

    if [ ${#matches[@]} -eq 0 ]; then
        echo -e "\033[31m❌ No workspace matching: $query\033[0m"
        return 1
    elif [ ${#matches[@]} -eq 1 ]; then
        cd "${matches[0]}"
        echo -e "\033[32m📂 Switched to:\033[0m \033[36m$(pwd)\033[0m"
    else
        echo -e "\033[33mMultiple workspaces match '$query':\033[0m"
        for m in "${matches[@]}"; do
            echo -e "  • $(basename "$m")"
        done
        cd "${matches[0]}"
        echo -e "\033[32m📂 Jumped to first match:\033[0m \033[36m$(pwd)\033[0m"
    fi
}

gcmt() {
    if [ $# -gt 0 ]; then
        git commit -m "$*"
    else
        git commit
    fi
}

gmergeu() {
    git merge "$@"
}

dclean() {
    find . -type d \( -name "bin" -o -name "obj" \) -prune -exec rm -rf {} + 2>/dev/null
    echo -e "\033[32m🧹 Cleaned all bin/ and obj/ folders.\033[0m"
}

sln-add() {
    local projs=($(find . -name "*.csproj" -not -path "*/bin/*" -not -path "*/obj/*" 2>/dev/null))
    if [ ${#projs[@]} -gt 0 ]; then
        dotnet sln add "${projs[@]}"
    else
        echo "No .csproj projects found."
    fi
}

clh() {
    if [ -n "$HISTFILE" ] && [ -f "$HISTFILE" ]; then
        > "$HISTFILE"
    fi
    history -c 2>/dev/null || true
    clear
    echo -e "\033[33m🧹 All command history has been cleared.\033[0m"
}

alias dkstac='docker stop $(docker ps -q) 2>/dev/null || echo "No running containers."'
alias dkrmac='docker rm -f $(docker ps -aq) 2>/dev/null || echo "No containers to remove."'
alias view-file="view"
alias find-file="ff"
alias grep-file="gf"
alias open-folder="f"
`)

	return b.String()
}

// GeneratePowerShell produces the complete shell initialization script for PowerShell on Windows.
func GeneratePowerShell() string {
	var b strings.Builder

	b.WriteString("# =============================================================================\n")
	b.WriteString("#  AGYX UNIFIED DEVELOPER SUITE — SHELL INITIALIZATION (POWERSHELL)\n")
	b.WriteString("#  Auto-generated from Go Single Source of Truth (catalog.go)\n")
	b.WriteString("#  Web-migrated modules (Apps, Git, Docker, Ollama/MCP, Mobile, Review):\n")
	b.WriteString("#  DevTools Studio -> http://127.0.0.1:3200\n")
	b.WriteString("# =============================================================================\n\n")

	// Suite Native Binaries Registration
	appsList := `"` + strings.Join(GetSuiteApps(), `", "`) + `"`
	b.WriteString(fmt.Sprintf(`$isWin = $IsWindows -or ($null -ne $env:OS -and $env:OS -like "*Windows*")
$exeSuffix = if ($isWin) { ".exe" } else { "" }
$hasWsl = $isWin -and [bool](Get-Command wsl -ErrorAction SilentlyContinue)
$suiteAppNames = @(%s)
foreach ($appName in $suiteAppNames) {
    $binPath = Join-Path $HOME ".local/bin/$appName$exeSuffix"
    if (-not (Test-Path $binPath) -and -not $isWin) { $binPath = Join-Path $HOME ".local/bin/$appName" }
    if (-not (Test-Path $binPath) -and $Global:ProfileRepoRoot) {
        $binPath = Join-Path $Global:ProfileRepoRoot "dist/windows/$appName.exe"
        if (-not (Test-Path $binPath)) { $binPath = Join-Path $Global:ProfileRepoRoot "bin/$appName" }
    }
    if (Test-Path $binPath) {
        Set-Item -Path "Function:$appName" -Value ([ScriptBlock]::Create("& '$binPath' @args")) -Force
    } elseif ($hasWsl) {
        Set-Item -Path "Function:$appName" -Value ([ScriptBlock]::Create("wsl $appName @args")) -Force
    }
}

`, appsList))

	// Emit Catalog
	b.WriteString("# --- Catalog Aliases & Functions ---\n")
	catalog := GetCatalog()
	for _, item := range catalog {
		switch item.Type {
		case SuiteApp:
			if len(item.Args) > 0 {
				argStr := strings.Join(item.Args, " ")
				b.WriteString(fmt.Sprintf("function %s { %s %s @args }\n", item.Name, item.Target, argStr))
			} else {
				b.WriteString(fmt.Sprintf("Set-Alias -Name '%s' -Value '%s' -Force\n", item.Name, item.Target))
			}
		case ExternalCli:
			if len(item.Args) > 0 {
				argStr := strings.Join(item.Args, " ")
				b.WriteString(fmt.Sprintf("function %s { %s %s @args }\n", item.Name, item.Target, argStr))
			} else {
				b.WriteString(fmt.Sprintf("Set-Alias -Name '%s' -Value '%s' -Force\n", item.Name, item.Target))
			}
		case AliasMapping:
			b.WriteString(fmt.Sprintf("Set-Alias -Name '%s' -Value '%s' -Force\n", item.Name, item.Target))
		}
	}
	b.WriteString("\n")

	// PowerShell Functions
	b.WriteString(`# --- Shell Functions & State Mutators ---
function proj {
    param([string]$Query)
    $baseDir = Join-Path $HOME "projects"
    if (-not (Test-Path -LiteralPath $baseDir)) {
        Write-Host "❌ Projects directory not found: $baseDir" -ForegroundColor Red
        return
    }
    $dirs = Get-ChildItem -LiteralPath $baseDir -Directory -ErrorAction SilentlyContinue
    if (-not $Query) {
        Write-Host "📂 Workspaces in $baseDir (Web Hub: http://127.0.0.1:3200/apps):" -ForegroundColor Cyan
        $i = 1
        foreach ($d in $dirs) {
            Write-Host "  [$i] $($d.Name) ($($d.FullName))" -ForegroundColor Green
            $i++
        }
        return
    }

    $matches = @($dirs | Where-Object { $_.Name -imatch $Query })
    if ($matches.Count -eq 0) {
        Write-Host "❌ No workspace matching: $Query" -ForegroundColor Red
        return
    }
    Set-Location -LiteralPath $matches[0].FullName
    Write-Host "📂 Switched to: $(Get-Location)" -ForegroundColor Green
}

function dclean {
    Get-ChildItem -Path . -Include bin,obj -Recurse -Directory -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
    Write-Host "🧹 Cleaned all bin/ and obj/ folders." -ForegroundColor Green
}

function sln-add {
    $projs = Get-ChildItem -Path . -Filter *.csproj -Recurse | Where-Object { $_.FullName -notmatch '[\\/](bin|obj)[\\/]' } | Select-Object -ExpandProperty FullName
    if ($projs) { dotnet sln add $projs } else { Write-Host "No .csproj projects found." -ForegroundColor Yellow }
}

function gcmt {
    if ($args.Count -gt 0) { git commit -m ($args -join " ") } else { git commit }
}

function gmergeu {
    git merge @args
}

function dkstac {
    $running = docker ps -q 2>$null
    if ($running) { docker stop $running } else { Write-Host "No running containers." -ForegroundColor Green }
}

function dkrmac {
    $allCont = docker ps -aq 2>$null
    if ($allCont) { docker rm -f $allCont } else { Write-Host "No containers to remove." -ForegroundColor Green }
}
`)

	return b.String()
}
