@echo off
setlocal EnableExtensions EnableDelayedExpansion

cd /d "%~dp0"

set "VERSION=dev"
set "COMMIT=unknown"
set "BUILD_DATE=unknown"

if exist VERSION (
    for /f "usebackq tokens=* delims=" %%v in ("VERSION") do (
        set "VERSION=%%v"
        goto :version_done
    )
)

:version_done

for /f "delims=" %%i in ('git rev-parse --short HEAD 2^>nul') do (
    set "COMMIT=%%i"
)

for /f "delims=" %%i in ('powershell -NoProfile -Command "[DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')" 2^>nul') do (
    set "BUILD_DATE=%%i"
)

set "MODULE=github.com/SmileLulz/runstash"

set "LDFLAGS=-s -w -X !MODULE!/src/cmd.Version=!VERSION! -X !MODULE!/src/cmd.Commit=!COMMIT! -X !MODULE!/src/cmd.BuildDate=!BUILD_DATE!"

if "%~1"=="" goto :usage
if /i "%~1"=="-h" goto :usage
if /i "%~1"=="--help" goto :usage
if /i "%~1"=="go" goto :run_go
if /i "%~1"=="cross" goto :run_cross
if /i "%~1"=="arch" goto :run_package
if /i "%~1"=="deb" goto :run_package
if /i "%~1"=="rpm" goto :run_package

echo Error: Unknown command "%~1" 1>&2
goto :usage

:run_go
set "CGO_ENABLED=0"

echo Building Runstash !VERSION! for Windows...

go build -trimpath -buildvcs=false -ldflags "!LDFLAGS!" -o runstash.exe ./src

if errorlevel 1 exit /b 1

echo.
echo Build complete: runstash.exe
exit /b 0

:run_cross
set "OUTDIR=dist"

if not "%~2"=="" set "OUTDIR=%~2"

if not exist "!OUTDIR!" mkdir "!OUTDIR!"

call :build_target "!OUTDIR!" linux amd64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" linux arm64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" linux arm 7
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" linux riscv64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" darwin amd64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" darwin arm64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" windows amd64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" windows arm64
if errorlevel 1 goto :failed

call :build_target "!OUTDIR!" android arm64
if errorlevel 1 goto :failed

echo.
echo Generating SHA-256 checksums...

powershell -NoProfile -Command "Get-ChildItem -LiteralPath '!OUTDIR!' -File | Where-Object { $_.Name -ne 'checksums.txt' } | Get-FileHash -Algorithm SHA256 | ForEach-Object { '{0}  {1}' -f $_.Hash.ToLower(), [IO.Path]::GetFileName($_.Path) } | Set-Content -Encoding ascii '!OUTDIR!\checksums.txt'"

if errorlevel 1 goto :failed

echo.
echo All builds completed.
echo Output: !OUTDIR!
exit /b 0

:build_target
set "BT_OUTDIR=%~1"
set "BT_OS=%~2"
set "BT_ARCH=%~3"
set "BT_GOARM=%~4"
set "BT_EXT="

if /i "!BT_OS!"=="windows" set "BT_EXT=.exe"

set "BT_OUT=!BT_OUTDIR!\runstash-!VERSION!-!BT_OS!-!BT_ARCH!!BT_EXT!"

echo.
echo Building !BT_OS!/!BT_ARCH! -^> !BT_OUT!

set "CGO_ENABLED=0"
set "GOOS=!BT_OS!"
set "GOARCH=!BT_ARCH!"
set "GOARM="

if not "!BT_GOARM!"=="" set "GOARM=!BT_GOARM!"

go build -trimpath -buildvcs=false -ldflags "!LDFLAGS!" -o "!BT_OUT!" ./src

if errorlevel 1 exit /b 1

exit /b 0

:run_package
echo Error: Package building is supported on Linux only. 1>&2
echo Use WSL or a native Linux environment. 1>&2
exit /b 1

:failed
echo Error: Build failed. 1>&2
exit /b 1

:usage
echo.
echo Runstash build utility
echo.
echo Usage: %~nx0 ^<command^>
echo.
echo Commands:
echo   go       Build for the current Windows architecture
echo   cross    Cross-compile all supported targets
echo.
echo Linux-only package commands:
echo   arch
echo   deb
echo   rpm
echo.
exit /b 1
