@echo off

setlocal EnableExtensions EnableDelayedExpansion

cd /d "%~dp0"

set "BASH="

for /f "delims=" %%i in ('where bash.exe 2^>nul') do (
    set "BASH=%%i"
    goto :found
)

for /f "delims=" %%i in ('where git.exe 2^>nul') do (
    set "GITDIR=%%~dpi"

    if exist "!GITDIR!..\bin\bash.exe" (
        set "BASH=!GITDIR!..\bin\bash.exe"
        goto :found
    )

    if exist "!GITDIR!..\..\bin\bash.exe" (
        set "BASH=!GITDIR!..\..\bin\bash.exe"
        goto :found
    )
)

:found

if not defined BASH (
    echo Error: bash.exe not found on PATH. 1>&2
    echo Install Git for Windows and enable command-line integration. 1>&2
    exit /b 1
)

where go.exe >nul 2>&1

if errorlevel 1 (
    echo Error: Go was not found on PATH. 1>&2
    exit /b 1
)

if not exist "%~dp0test.sh" (
    echo Error: test.sh not found. 1>&2
    exit /b 1
)

"%BASH%" "%~dp0test.sh" %*

exit /b %ERRORLEVEL%
