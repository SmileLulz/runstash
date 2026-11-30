@echo off
setlocal

cd /d "%~dp0"

echo Removing Runstash build artifacts...

if exist runstash.exe del /f /q runstash.exe
if exist runstash del /f /q runstash

if exist dist rd /s /q dist
if exist man rd /s /q man
if exist build rd /s /q build

if exist packaging\arch\src rd /s /q packaging\arch\src
if exist packaging\arch\pkg rd /s /q packaging\arch\pkg

del /f /q packaging\arch\*.pkg.tar.zst 2>nul
del /f /q packaging\arch\*.src.tar.* 2>nul

echo Done.

endlocal
