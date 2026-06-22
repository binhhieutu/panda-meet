$ErrorActionPreference = "Stop"

$baseUrl = $env:PANDA_API_URL
if ([string]::IsNullOrWhiteSpace($baseUrl)) {
  $baseUrl = "http://127.0.0.1:8080"
}
$baseUrl = $baseUrl.TrimEnd("/")

$health = Invoke-WebRequest -Uri "$baseUrl/healthz" -UseBasicParsing
if ($health.StatusCode -ne 200 -or $health.Content -ne "ok`n") {
  throw "healthz failed with status $($health.StatusCode) and body '$($health.Content)'"
}

$ready = Invoke-WebRequest -Uri "$baseUrl/readyz" -UseBasicParsing
if ($ready.StatusCode -ne 200) {
  throw "readyz failed with status $($ready.StatusCode)"
}

if ($env:PANDA_SMOKE_AUTH -eq "1") {
  $workspaceID = "11111111-1111-4111-8111-111111111111"
  $email = "alice@panda.test"
  $password = "PandaMeet123!"

  $loginBody = @{
    workspace_id = $workspaceID
    email = $email
    password = $password
  } | ConvertTo-Json
  $login = Invoke-RestMethod -Method Post -Uri "$baseUrl/api/auth/login" -ContentType "application/json" -Body $loginBody
  if ([string]::IsNullOrWhiteSpace($login.access_token) -or [string]::IsNullOrWhiteSpace($login.refresh_token)) {
    throw "auth login failed to return access_token and refresh_token"
  }

  $me = Invoke-RestMethod -Method Get -Uri "$baseUrl/api/auth/me" -Headers @{ Authorization = "Bearer $($login.access_token)" }
  if ($me.email -ne $email) {
    throw "auth me returned email '$($me.email)', want '$email'"
  }

  $refreshBody = @{
    refresh_token = $login.refresh_token
  } | ConvertTo-Json
  $refresh = Invoke-RestMethod -Method Post -Uri "$baseUrl/api/auth/refresh" -ContentType "application/json" -Body $refreshBody
  if ([string]::IsNullOrWhiteSpace($refresh.access_token) -or [string]::IsNullOrWhiteSpace($refresh.refresh_token)) {
    throw "auth refresh failed to return access_token and refresh_token"
  }

  $logoutBody = @{
    refresh_token = $refresh.refresh_token
  } | ConvertTo-Json
  $logout = Invoke-WebRequest -Method Post -Uri "$baseUrl/api/auth/logout" -ContentType "application/json" -Body $logoutBody -UseBasicParsing
  if ($logout.StatusCode -ne 204) {
    throw "auth logout failed with status $($logout.StatusCode)"
  }
}

Write-Host "panda foundation smoke passed"
