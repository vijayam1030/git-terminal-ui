@echo off
echo Building Git-UE...
go mod download
go build -ldflags="-s -w" -o git-ue.exe
if %ERRORLEVEL% EQU 0 (
    echo.
    echo Build successful! Run git-ue.exe to start.
) else (
    echo.
    echo Build failed. Make sure Go is installed and in PATH.
)
