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

function Assert-CallEnded {
  param(
    $Value,
    [string]$Name
  )

  if ($Value -eq "CALL_STATUS_ENDED" -or $Value -eq 2 -or [string]$Value -eq "2") {
    return
  }
  throw "$Name is '$Value', want CALL_STATUS_ENDED or 2"
}

function Assert-RecordingActive {
  param(
    $Value,
    [string]$Name
  )

  if ($Value -eq "RECORDING_STATUS_ACTIVE" -or $Value -eq 2 -or [string]$Value -eq "2") {
    return
  }
  throw "$Name is '$Value', want RECORDING_STATUS_ACTIVE or 2"
}

function Assert-RecordingCompleted {
  param(
    $Value,
    [string]$Name
  )

  if ($Value -eq "RECORDING_STATUS_COMPLETED" -or $Value -eq 3 -or [string]$Value -eq "3") {
    return
  }
  throw "$Name is '$Value', want RECORDING_STATUS_COMPLETED or 3"
}

function Get-JsonArray {
  param(
    $Object,
    [string]$PropertyName,
    [string]$Name
  )

  $property = $Object.PSObject.Properties[$PropertyName]
  if ($null -eq $property) {
    return @()
  }
  if ($property.Value -isnot [array]) {
    throw "$Name is '$($property.Value.GetType().FullName)', want JSON array"
  }
  return @($property.Value)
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

  $rpcHeaders = @{ Authorization = "Bearer $($rpcLogin.session.accessToken)" }
  $memberList = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.MemberService/ListMembers" -ContentType "application/json" -Headers $rpcHeaders -Body "{}"
  $members = @()
  if ($null -ne $memberList.members) {
    $members = @($memberList.members)
  }
  if ($members.Count -lt 3) {
    throw "member rpc returned $($members.Count) members, want at least 3"
  }

  $bob = $members | Where-Object { $_.user.email -eq "bob@panda.test" } | Select-Object -First 1
  $charlie = $members | Where-Object { $_.user.email -eq "charlie@panda.test" } | Select-Object -First 1
  Assert-NonEmpty $bob.user.id "bob user id"
  Assert-NonEmpty $charlie.user.id "charlie user id"

  $groupRoomBody = @{
    name = "Smoke group $(Get-Date -Format 'yyyyMMddHHmmss')"
    memberUserIds = @($bob.user.id, $charlie.user.id)
  } | ConvertTo-Json -Depth 4
  $groupRoom = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RoomService/CreateGroupRoom" -ContentType "application/json" -Headers $rpcHeaders -Body $groupRoomBody
  Assert-NonEmpty $groupRoom.room.id "group room id"

  $chatBody = "Smoke chat $(Get-Date -Format 'yyyyMMddHHmmss')"
  $sendMessageBody = @{
    roomId = $groupRoom.room.id
    body = "  $chatBody  "
  } | ConvertTo-Json
  $sentMessage = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.ChatService/SendMessage" -ContentType "application/json" -Headers $rpcHeaders -Body $sendMessageBody
  Assert-NonEmpty $sentMessage.message.id "chat message id"
  if ($sentMessage.message.body -ne $chatBody) {
    throw "send message returned body '$($sentMessage.message.body)', want '$chatBody'"
  }

  $listMessagesBody = @{
    roomId = $groupRoom.room.id
    pageSize = 10
  } | ConvertTo-Json
  $listMessages = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.ChatService/ListMessages" -ContentType "application/json" -Headers $rpcHeaders -Body $listMessagesBody
  $chatMessages = Get-JsonArray $listMessages "messages" "chat messages"
  if ($chatMessages.Count -lt 1) {
    throw "chat list returned $($chatMessages.Count) messages, want at least 1"
  }
  $listedMessage = $chatMessages | Where-Object { $_.id -eq $sentMessage.message.id } | Select-Object -First 1
  if ($null -eq $listedMessage) {
    throw "chat list did not include sent message '$($sentMessage.message.id)'"
  }
  if ($listedMessage.body -ne $chatBody) {
    throw "listed chat body '$($listedMessage.body)', want '$chatBody'"
  }

  $roomList = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RoomService/ListRooms" -ContentType "application/json" -Headers $rpcHeaders -Body "{}"
  $rooms = @()
  if ($null -ne $roomList.rooms) {
    $rooms = @($roomList.rooms)
  }
  if ($rooms.Count -lt 1) {
    throw "room rpc returned $($rooms.Count) rooms, want at least 1"
  }

  $startGroupCallBody = @{
    roomId = $groupRoom.room.id
  } | ConvertTo-Json
  $startGroupCall = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.CallService/StartGroupCall" -ContentType "application/json" -Headers $rpcHeaders -Body $startGroupCallBody
  Assert-NonEmpty $startGroupCall.call.id "start group call id"
  Assert-NonEmpty $startGroupCall.call.livekitRoomName "start group call livekitRoomName"
  Assert-NonEmpty $startGroupCall.livekit.token "start group call livekit token"
  Assert-NonEmpty $startGroupCall.livekit.roomName "start group call livekit roomName"
  Assert-NonEmpty $startGroupCall.livekit.url "start group call livekit url"

  $callID = $startGroupCall.call.id
  $joinCallBody = @{
    callSessionId = $callID
  } | ConvertTo-Json
  $joinCall = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.CallService/JoinCall" -ContentType "application/json" -Headers $rpcHeaders -Body $joinCallBody
  if ($joinCall.call.id -ne $callID) {
    throw "join call returned call id '$($joinCall.call.id)', want '$callID'"
  }
  Assert-NonEmpty $joinCall.livekit.token "join call livekit token"
  Assert-NonEmpty $joinCall.livekit.roomName "join call livekit roomName"
  Assert-NonEmpty $joinCall.livekit.url "join call livekit url"

  $listRecordingsBody = @{
    callSessionId = $callID
  } | ConvertTo-Json
  $listRecordings = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RecordingService/ListRecordings" -ContentType "application/json" -Headers $rpcHeaders -Body $listRecordingsBody
  [void](Get-JsonArray $listRecordings "recordings" "list recordings recordings")

  if ($env:PANDA_SMOKE_RECORDING -eq "1") {
    $startRecording = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RecordingService/StartRecording" -ContentType "application/json" -Headers $rpcHeaders -Body $listRecordingsBody
    Assert-NonEmpty $startRecording.recording.id "start recording id"
    Assert-NonEmpty $startRecording.recording.egressId "start recording egressId"
    Assert-NonEmpty $startRecording.recording.objectKey "start recording objectKey"
    Assert-RecordingActive $startRecording.recording.status "start recording status"

    $recordingID = $startRecording.recording.id
    $stopRecordingBody = @{
      recordingId = $recordingID
    } | ConvertTo-Json
    $stopRecording = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RecordingService/StopRecording" -ContentType "application/json" -Headers $rpcHeaders -Body $stopRecordingBody
    if ($stopRecording.recording.id -ne $recordingID) {
      throw "stop recording returned recording id '$($stopRecording.recording.id)', want '$recordingID'"
    }
    Assert-RecordingCompleted $stopRecording.recording.status "stop recording status"
    Assert-NonEmpty $stopRecording.recording.objectKey "stop recording objectKey"

    $recordingListAfterStop = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RecordingService/ListRecordings" -ContentType "application/json" -Headers $rpcHeaders -Body $listRecordingsBody
    $recordingsAfterStop = Get-JsonArray $recordingListAfterStop "recordings" "recording list after stop recordings"
    if ($recordingsAfterStop.Count -lt 1) {
      throw "recording list after stop returned 0 recordings, want at least 1"
    }

    $playback = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.RecordingService/GetRecordingPlaybackUrl" -ContentType "application/json" -Headers $rpcHeaders -Body $stopRecordingBody
    Assert-NonEmpty $playback.url "recording playback url"
  }

  $endCallBody = @{
    callSessionId = $callID
  } | ConvertTo-Json
  $endCall = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.CallService/EndCall" -ContentType "application/json" -Headers $rpcHeaders -Body $endCallBody
  if ($endCall.call.id -ne $callID) {
    throw "end call returned call id '$($endCall.call.id)', want '$callID'"
  }
  Assert-CallEnded $endCall.call.status "end call status"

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
