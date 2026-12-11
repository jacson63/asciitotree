@echo off
rem Build list2tree.exe and tree2list.exe into bin\ at the project root
cd /d "%~dp0..\.."
if not exist bin mkdir bin

go build -o bin\list2tree.exe .\src\cmd\list2tree || exit /b 1
go build -o bin\tree2list.exe .\src\cmd\tree2list || exit /b 1

echo built: %CD%\bin
