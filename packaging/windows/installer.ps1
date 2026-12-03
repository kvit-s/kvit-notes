# Compiles the Windows installer on Windows from the portable zip, which
# packaging/windows/build-windows.sh --no-installer made on Linux, so the
# installer installs exactly the files of the zip. The release workflow
# (.github/workflows/release.yml) runs it on a GitHub Windows machine; on the
# WSL development machine build-windows.sh compiles the installer itself.
#
#   installer.ps1 -Zip dist\Kvit_Notes-<version>-windows-x64.zip -OutputDir dist
#       writes dist\Kvit_Notes-<version>-setup.exe
#   installer.ps1 -Zip dist\Kvit_Notes-<version>-windows-x64.zip -OutputDir <folder> -Test
#       builds the test installer, which has its own AppId, name and ProgID,
#       into <folder>, then runs test-windows.ps1 with it and the zip, as
#       test-windows.sh does from WSL; the work folder is
#       %TEMP%\kvit-notes-packaging-test, emptied first and kept afterwards
#
# The version comes from the zip's name, and must start with baseVersion in
# cmd/kvit-notes/version.go, as packaging/lib.sh requires. Inno Setup 6's
# ISCC.exe is -Iscc, else KVIT_ISCC, else ISCC.exe on the PATH, else the
# places packaging/windows/wsl.sh looks in. Runs in Windows PowerShell 5.1
# and in PowerShell 7.

param(
    [Parameter(Mandatory)] [string]$Zip,
    [Parameter(Mandatory)] [string]$OutputDir,
    [string]$Iscc = $env:KVIT_ISCC,
    [switch]$Test
)
$ErrorActionPreference = 'Stop'
$Repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$Zip = (Resolve-Path $Zip).Path

# ── The version
$Name = [IO.Path]::GetFileNameWithoutExtension($Zip)
if ($Name -notmatch '^Kvit_Notes-(.+)-windows-x64$') {
    throw "$Zip is not named Kvit_Notes-<version>-windows-x64.zip"
}
$Version = $Matches[1]
$line = Select-String -Path (Join-Path $Repo 'cmd\kvit-notes\version.go') -Pattern '^const baseVersion = "(\d+\.\d+\.\d+)"$'
if (-not $line) { throw 'could not read baseVersion from cmd\kvit-notes\version.go' }
$BaseVersion = $line.Matches[0].Groups[1].Value
if ($Version -notmatch '^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$' -or
    -not ($Version -eq $BaseVersion -or $Version.StartsWith("$BaseVersion-") -or $Version.StartsWith("$BaseVersion+"))) {
    throw "version '$Version' (from the zip's name) is not SemVer starting with the base version $BaseVersion"
}

# ── Inno Setup's compiler
if (-not $Iscc) {
    $onPath = Get-Command ISCC.exe -ErrorAction SilentlyContinue
    if ($onPath) {
        $Iscc = $onPath.Source
    } else {
        $Iscc = @("${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
                  "$env:ProgramFiles\Inno Setup 6\ISCC.exe",
                  "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe") |
            Where-Object { Test-Path $_ } | Select-Object -First 1
    }
}
if (-not $Iscc -or -not (Test-Path $Iscc)) {
    throw 'Inno Setup 6 (ISCC.exe) was not found; install it from https://jrsoftware.org/isdl.php, or pass -Iscc'
}
Write-Output "Inno Setup: $Iscc"

# ── The tree to install: the zip's one top folder
$Unzipped = Join-Path ([IO.Path]::GetTempPath()) "kvit-notes-installer-$PID"
if (Test-Path $Unzipped) { Remove-Item -Recurse -Force $Unzipped }
Expand-Archive -Path $Zip -DestinationPath $Unzipped
$Stage = Join-Path $Unzipped $Name
if (-not (Test-Path (Join-Path $Stage 'kvit-notes.exe'))) {
    throw "$Zip has no folder $Name with kvit-notes.exe in it"
}

# ── The installer
#
# The test product's identity is test-windows.sh's: it must differ from the
# real product's AppId, name and ProgID, so installing and uninstalling it
# cannot touch a real Kvit Notes installation. test-windows.ps1 refuses the
# real identity.
$TestAppId = '5E0C6B7A-3D1F-4C2B-9A8E-7F60D1B2C3A4'
$TestName = 'Kvit Notes Packaging Test'
$TestProgId = 'KvitNotesPackagingTest.md'

New-Item -ItemType Directory -Force $OutputDir | Out-Null
$OutputDir = (Resolve-Path $OutputDir).Path
$defines = @("/DKvitVersion=$Version", "/DKvitVersionNumeric=$BaseVersion",
             "/DStageDir=$Stage", "/DOutputDir=$OutputDir")
if ($Test) {
    $OutputBase = "Kvit_Notes-$Version-packaging-test-setup"
    $defines += @("/DKvitAppId={{$TestAppId}", "/DKvitAppName=$TestName",
                  "/DKvitProgId=$TestProgId", "/DKvitOutputBase=$OutputBase")
} else {
    $OutputBase = "Kvit_Notes-$Version-setup"
}
$Setup = Join-Path $OutputDir "$OutputBase.exe"
if (Test-Path $Setup) { Remove-Item -Force $Setup }
& $Iscc /Q @defines (Join-Path $Repo 'packaging\windows\kvit-notes.iss')
if ($LASTEXITCODE -ne 0) { throw "ISCC.exe failed with exit code $LASTEXITCODE" }
if (-not (Test-Path $Setup)) { throw "Inno Setup did not write $Setup" }
Write-Output "wrote $Setup"
Remove-Item -Recurse -Force $Unzipped

if (-not $Test) { exit 0 }

# ── Trying the zip and the test installer
$Work = Join-Path ([IO.Path]::GetTempPath()) 'kvit-notes-packaging-test'
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
Copy-Item $Zip, $Setup $Work
# test-windows.ps1 ends with exit 1 when a check failed, and without exit
# when all passed.
$global:LASTEXITCODE = 0
& (Join-Path $PSScriptRoot 'test-windows.ps1') `
    -Work $Work `
    -Zip (Join-Path $Work (Split-Path $Zip -Leaf)) `
    -Setup (Join-Path $Work (Split-Path $Setup -Leaf)) `
    -AppId $TestAppId `
    -AppName $TestName `
    -ProgId $TestProgId `
    -SelfTest program
exit $LASTEXITCODE
