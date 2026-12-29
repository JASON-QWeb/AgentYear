# Run only on a disposable hosted Windows runner.
$ErrorActionPreference = "Stop"
if ($env:GITHUB_ACTIONS -ne "true" -or $env:RUNNER_ENVIRONMENT -ne "github-hosted") {
  throw "This check requires a fresh GitHub-hosted runner."
}
$setup = Get-Item release/*-windows-x64-setup.exe
$installed = Join-Path $env:LOCALAPPDATA "Programs/AgentYear/AgentYear.exe"
$installer = Start-Process $setup.FullName -ArgumentList "/S" -PassThru -Wait
if ($installer.ExitCode -ne 0 -or -not (Test-Path $installed)) { throw "Setup failed." }
$portable = Get-Item release/*-windows-x64.exe
if ((Get-FileHash $installed).Hash -ne (Get-FileHash $portable.FullName).Hash) {
  throw "Installed and portable executables differ."
}
$app = Start-Process $installed -PassThru
try {
  # English hosted runners only receive this title after JS calls the Go bridge.
  $deadline = (Get-Date).AddSeconds(45)
  do {
    Start-Sleep -Milliseconds 500
    $app.Refresh()
    if ($app.HasExited) { throw "Desktop process exited with $($app.ExitCode)." }
  } until ($app.MainWindowTitle -eq "Your Year with Agents" -or (Get-Date) -ge $deadline)
  if ($app.MainWindowTitle -ne "Your Year with Agents") {
    throw "WebView2 did not initialize. Window title was $($app.MainWindowTitle)"
  }
  Write-Output "Installed app called the native bridge and selected English."
} finally {
  if (-not $app.HasExited) { Stop-Process -Id $app.Id -Force }
}
