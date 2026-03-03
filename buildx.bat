@ECHO OFF

REM This assumes the "chilkat" module has already been built.
REM Chilkat comes with 2 examples: chilkat_example1 and chilkat_example2
REM This script builds chilkat_example1
SET "InitialDir=%CD%"

SET InstallDir=C:\repo\e-invoice
REM Do NOT use parentheses around the text after the "=".
SET CGO_LDFLAGS=-L%InstallDir%/native_c_lib -lchilkatExt -lws2_32 -lstdc++

CD /d "%InstallDir%\gofiber-einvoice"

@REM go mod init einvoice
go mod edit -replace chilkat=../chilkat
go mod tidy


ECHO Building gofiber-einvoice
ECHO The 1st time building takes a long time, but subsequent builds are fast.
ECHO If "go build" fails, run "go build -x 2>buildLog.txt"
swag init
go build -ldflags "-s -w" -buildvcs=false

CD /d %InitialDir%


