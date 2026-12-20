@echo off
setlocal
set "SKILL_DIR=%~dp0.."
set "BUILD_DIR=%SKILL_DIR%\bin"
if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"
set "BINARY=%BUILD_DIR%\excel-config-extractor.exe"
cd /d "%SKILL_DIR%"
go build -o "%BINARY%" ./cmd/excel-config-extractor
if errorlevel 1 exit /b %ERRORLEVEL%
"%BINARY%" %*
exit /b %ERRORLEVEL%
