$ErrorActionPreference = "Stop"

$baseUrl = $env:PANDA_API_URL
if ([string]::IsNullOrWhiteSpace($baseUrl)) {
  $baseUrl = "http://127.0.0.1:8080"
}
$baseUrl = $baseUrl.TrimEnd("/")

function Assert-NonEmpty {
  param(
    [string]$Value,
    [string]$Name
  )

  if ([string]::IsNullOrWhiteSpace($Value)) {
    throw "$Name is empty"
  }
}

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
  Assert-NonEmpty $login.access_token "auth login access_token"
  Assert-NonEmpty $login.refresh_token "auth login refresh_token"

  $rpcLoginBody = @{
    workspaceId = $workspaceID
    email = $email
    password = $password
  } | ConvertTo-Json
  $rpcLogin = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.AuthService/Login" -ContentType "application/json" -Body $rpcLoginBody
  Assert-NonEmpty $rpcLogin.session.accessToken "connectrpc access token"
  Assert-NonEmpty $rpcLogin.session.refreshToken "connectrpc refresh token"

  $me = Invoke-RestMethod -Method Get -Uri "$baseUrl/api/auth/me" -Headers @{ Authorization = "Bearer $($login.access_token)" }
  if ($me.email -ne $email) {
    throw "auth me returned email '$($me.email)', want '$email'"
  }

  $refreshBody = @{
    refresh_token = $login.refresh_token
  } | ConvertTo-Json
  $refresh = Invoke-RestMethod -Method Post -Uri "$baseUrl/api/auth/refresh" -ContentType "application/json" -Body $refreshBody
  Assert-NonEmpty $refresh.access_token "auth refresh access_token"
  Assert-NonEmpty $refresh.refresh_token "auth refresh refresh_token"

  $logoutBody = @{
    refresh_token = $refresh.refresh_token
  } | ConvertTo-Json
  $logout = Invoke-WebRequest -Method Post -Uri "$baseUrl/api/auth/logout" -ContentType "application/json" -Body $logoutBody -UseBasicParsing
  if ($logout.StatusCode -ne 204) {
    throw "auth logout failed with status $($logout.StatusCode)"
  }
}

Write-Host "panda foundation smoke passed"
