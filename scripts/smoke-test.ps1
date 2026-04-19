$ErrorActionPreference = 'Stop'
Write-Host '[smoke] start'
if (Test-Path '.\VERSION') {
  Write-Host ('[smoke] version=' + (Get-Content -Raw '.\VERSION').Trim())
}
go test ./...
Write-Host '[smoke] ok'
