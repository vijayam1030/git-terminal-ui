# Installation Guide for Git-UE

## Step 1: Install Go

### Option A: Using winget (Recommended for Windows 10/11)
```powershell
winget install GoLang.Go
```

### Option B: Using Chocolatey
```powershell
choco install golang
```

### Option C: Manual Download
1. Download Go from: https://go.dev/dl/
2. Download the Windows installer (go1.21.x.windows-amd64.msi or later)
3. Run the installer
4. Restart your terminal

### Verify Installation
```powershell
go version
```
You should see something like: `go version go1.21.x windows/amd64`

## Step 2: Build Git-UE

After Go is installed, open a new terminal in this directory and run:

```powershell
.\build.bat
```

Or manually:
```powershell
go mod download
go build -o git-ue.exe
```

## Step 3: Run Git-UE

Navigate to any Git repository and run:
```powershell
.\git-ue.exe
```

Or add the directory to your PATH to run it from anywhere:
```powershell
# Add to PATH temporarily (current session only)
$env:Path += ";C:\charry\project\language\random\git-ue"

# Now you can run from any git repo:
git-ue
```

## Alternative: Use Pre-built Binaries

If you prefer not to install Go, you can:
1. Ask someone with Go installed to build it for you
2. Use GitHub Actions to build releases
3. Consider using Python version instead (see PYTHON.md)

## Troubleshooting

### "go: not recognized as a command"
- Close and reopen your terminal after installing Go
- Or restart VS Code
- Check that Go is in PATH: `echo $env:Path` (should include Go)

### Build errors
- Make sure you have Go 1.21 or higher: `go version`
- Run `go mod tidy` to clean up dependencies
- Check that Git is installed: `git --version`

### Runtime errors
- Must be run from within a Git repository
- Git must be installed and accessible from terminal
