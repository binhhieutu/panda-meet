# Panda Meet ConnectRPC Contract Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the typed ConnectRPC API contract foundation for Panda Meet and expose AuthService through ConnectRPC while keeping the existing HTTP JSON auth endpoints available for local smoke compatibility.

**Architecture:** Keep shared API definitions under root `proto/` and generated Go code under `apps/api/gen/` so future web/mobile clients can generate from the same contract. Use Buf as a Go-managed tool from `apps/api/go.mod`, mount generated ConnectRPC handlers in the existing `net/http` router, and wrap the existing auth service without duplicating business logic.

**Tech Stack:** Protobuf, Buf, `protoc-gen-go`, `protoc-gen-connect-go`, ConnectRPC Go, `net/http`, existing auth service/repository layer.

---

## Scope Check

This phase covers:

- Root Buf config and MVP `.proto` files for auth, members, rooms, chat, calls, and recordings.
- Go code generation into `apps/api/gen`.
- AuthService ConnectRPC handler backed by the existing auth service.
- Router/app composition for the ConnectRPC auth path.
- Runbook and smoke script notes for the typed auth API.

This phase intentionally does not implement room persistence APIs, chat APIs, call state, LiveKit token issuance, WebSocket events, recording, MinIO, or the React/Vite app. Those modules use the contract from this phase in later phases.

## File Structure

Create:

- `buf.yaml` - Buf workspace config for root `proto/`.
- `buf.gen.yaml` - Go and ConnectRPC generation config.
- `proto/panda/meet/v1/common.proto` - shared DTOs and enums.
- `proto/panda/meet/v1/auth.proto` - AuthService contract.
- `proto/panda/meet/v1/member.proto` - MemberService contract.
- `proto/panda/meet/v1/room.proto` - RoomService contract.
- `proto/panda/meet/v1/chat.proto` - ChatService contract.
- `proto/panda/meet/v1/call.proto` - CallService contract.
- `proto/panda/meet/v1/recording.proto` - RecordingService contract.
- `apps/api/internal/platform/contracts/contracts_test.go` - static contract tests.
- `apps/api/internal/modules/auth/rpc.go` - ConnectRPC handler adapter for auth.
- `apps/api/internal/modules/auth/rpc_test.go` - ConnectRPC auth behavior tests.

Modify:

- `apps/api/go.mod` and `apps/api/go.sum` - add Buf as a managed Go tool plus ConnectRPC/protobuf dependencies.
- `apps/api/internal/app/app.go` - mount the generated AuthService path.
- `apps/api/internal/app/app_composition.go` - compose auth RPC handler beside the existing JSON handler.
- `apps/api/internal/app/app_composition_test.go` - assert auth RPC handler composition/mount behavior.
- `Makefile` - add `panda-proto` and include proto generation in `panda-api-generate`.
- `scripts/panda-smoke.ps1` - optionally exercise ConnectRPC login when auth smoke is enabled.
- `docs/panda-meet/foundation-runbook.md` - document proto generation and ConnectRPC auth path.

Generated:

- `apps/api/gen/panda/meet/v1/*.pb.go`
- `apps/api/gen/panda/meet/v1/meetv1connect/*.connect.go`

## Task 1: Proto Contract Tests And Schema Files

**Files:**

- Create: `apps/api/internal/platform/contracts/contracts_test.go`
- Create: `buf.yaml`
- Create: `buf.gen.yaml`
- Create: `proto/panda/meet/v1/common.proto`
- Create: `proto/panda/meet/v1/auth.proto`
- Create: `proto/panda/meet/v1/member.proto`
- Create: `proto/panda/meet/v1/room.proto`
- Create: `proto/panda/meet/v1/chat.proto`
- Create: `proto/panda/meet/v1/call.proto`
- Create: `proto/panda/meet/v1/recording.proto`

- [ ] **Step 1: Write the failing static contract tests**

Create `apps/api/internal/platform/contracts/contracts_test.go`:

```go
package contracts

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProtoContractsDefineMVPServices(t *testing.T) {
	root := repoRoot(t)
	cases := map[string][]string{
		"auth.proto": {
			"service AuthService",
			"rpc Login",
			"rpc RefreshToken",
			"rpc Logout",
			"rpc Me",
			"message Session",
		},
		"member.proto": {
			"service MemberService",
			"rpc ListMembers",
		},
		"room.proto": {
			"service RoomService",
			"rpc ListRooms",
			"rpc CreateDirectRoom",
			"rpc CreateGroupRoom",
			"rpc GetRoom",
		},
		"chat.proto": {
			"service ChatService",
			"rpc ListMessages",
			"rpc SendMessage",
		},
		"call.proto": {
			"service CallService",
			"rpc StartDirectCall",
			"rpc StartGroupCall",
			"rpc JoinCall",
			"rpc EndCall",
			"message LiveKitJoin",
		},
		"recording.proto": {
			"service RecordingService",
			"rpc StartRecording",
			"rpc StopRecording",
			"rpc ListRecordings",
			"rpc GetRecordingPlaybackUrl",
		},
	}
	for name, fragments := range cases {
		body := readProto(t, root, name)
		for _, fragment := range fragments {
			if !strings.Contains(body, fragment) {
				t.Fatalf("%s missing %q", name, fragment)
			}
		}
	}
}

func TestProtoFilesDeclareGoPackage(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "proto", "panda", "meet", "v1")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read proto dir: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".proto") {
			continue
		}
		body := readProto(t, root, entry.Name())
		if !strings.Contains(body, `option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";`) {
			t.Fatalf("%s missing stable go_package option", entry.Name())
		}
	}
}

func readProto(t *testing.T, root string, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, "proto", "panda", "meet", "v1", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(body)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", ".."))
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/contracts'
```

Expected: FAIL because the root `proto/panda/meet/v1` directory and proto files do not exist.

- [ ] **Step 3: Add Buf config**

Create `buf.yaml`:

```yaml
version: v2
modules:
  - path: proto
lint:
  use:
    - STANDARD
breaking:
  use:
    - FILE
```

Create `buf.gen.yaml`:

```yaml
version: v2
plugins:
  - remote: buf.build/protocolbuffers/go
    out: apps/api/gen
    opt:
      - paths=source_relative
  - remote: buf.build/connectrpc/go
    out: apps/api/gen
    opt:
      - paths=source_relative
```

- [ ] **Step 4: Add shared proto types**

Create `proto/panda/meet/v1/common.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "google/protobuf/timestamp.proto";

message User {
  string id = 1;
  string workspace_id = 2;
  string email = 3;
  string display_name = 4;
  string avatar_url = 5;
  string role = 6;
  bool active = 7;
}

message Member {
  User user = 1;
  string presence = 2;
}

enum RoomType {
  ROOM_TYPE_UNSPECIFIED = 0;
  ROOM_TYPE_DIRECT = 1;
  ROOM_TYPE_GROUP = 2;
}

message Room {
  string id = 1;
  string workspace_id = 2;
  string name = 3;
  RoomType type = 4;
  string created_by = 5;
  google.protobuf.Timestamp created_at = 6;
}

message ChatMessage {
  string id = 1;
  string workspace_id = 2;
  string room_id = 3;
  string sender_id = 4;
  string body = 5;
  google.protobuf.Timestamp created_at = 6;
}

enum CallStatus {
  CALL_STATUS_UNSPECIFIED = 0;
  CALL_STATUS_ACTIVE = 1;
  CALL_STATUS_ENDED = 2;
}

message CallSession {
  string id = 1;
  string workspace_id = 2;
  string room_id = 3;
  string livekit_room_name = 4;
  RoomType type = 5;
  CallStatus status = 6;
  string started_by = 7;
  google.protobuf.Timestamp started_at = 8;
  google.protobuf.Timestamp ended_at = 9;
}

message LiveKitJoin {
  string room_name = 1;
  string participant_identity = 2;
  string token = 3;
  string url = 4;
}

enum RecordingStatus {
  RECORDING_STATUS_UNSPECIFIED = 0;
  RECORDING_STATUS_STARTING = 1;
  RECORDING_STATUS_ACTIVE = 2;
  RECORDING_STATUS_COMPLETED = 3;
  RECORDING_STATUS_FAILED = 4;
}

message Recording {
  string id = 1;
  string workspace_id = 2;
  string call_session_id = 3;
  string egress_id = 4;
  RecordingStatus status = 5;
  string object_key = 6;
  string started_by = 7;
  google.protobuf.Timestamp started_at = 8;
  google.protobuf.Timestamp ended_at = 9;
  int64 duration_seconds = 10;
}
```

- [ ] **Step 5: Add service proto files**

Create `proto/panda/meet/v1/auth.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service AuthService {
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
  rpc Logout(LogoutRequest) returns (LogoutResponse);
  rpc Me(MeRequest) returns (MeResponse);
}

message LoginRequest {
  string workspace_id = 1;
  string email = 2;
  string password = 3;
}

message RefreshTokenRequest {
  string refresh_token = 1;
}

message LoginResponse {
  Session session = 1;
}

message RefreshTokenResponse {
  Session session = 1;
}

message LogoutRequest {
  string refresh_token = 1;
}

message LogoutResponse {}

message MeRequest {}

message MeResponse {
  User user = 1;
}

message Session {
  string access_token = 1;
  string refresh_token = 2;
  User user = 3;
}
```

Create `proto/panda/meet/v1/member.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service MemberService {
  rpc ListMembers(ListMembersRequest) returns (ListMembersResponse);
}

message ListMembersRequest {}

message ListMembersResponse {
  repeated Member members = 1;
}
```

Create `proto/panda/meet/v1/room.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service RoomService {
  rpc ListRooms(ListRoomsRequest) returns (ListRoomsResponse);
  rpc CreateDirectRoom(CreateDirectRoomRequest) returns (CreateDirectRoomResponse);
  rpc CreateGroupRoom(CreateGroupRoomRequest) returns (CreateGroupRoomResponse);
  rpc GetRoom(GetRoomRequest) returns (GetRoomResponse);
}

message ListRoomsRequest {}

message ListRoomsResponse {
  repeated Room rooms = 1;
}

message CreateDirectRoomRequest {
  string peer_user_id = 1;
}

message CreateDirectRoomResponse {
  Room room = 1;
}

message CreateGroupRoomRequest {
  string name = 1;
  repeated string member_user_ids = 2;
}

message CreateGroupRoomResponse {
  Room room = 1;
}

message GetRoomRequest {
  string room_id = 1;
}

message GetRoomResponse {
  Room room = 1;
}
```

Create `proto/panda/meet/v1/chat.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service ChatService {
  rpc ListMessages(ListMessagesRequest) returns (ListMessagesResponse);
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);
}

message ListMessagesRequest {
  string room_id = 1;
  int32 page_size = 2;
  string page_token = 3;
}

message ListMessagesResponse {
  repeated ChatMessage messages = 1;
  string next_page_token = 2;
}

message SendMessageRequest {
  string room_id = 1;
  string body = 2;
}

message SendMessageResponse {
  ChatMessage message = 1;
}
```

Create `proto/panda/meet/v1/call.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service CallService {
  rpc StartDirectCall(StartDirectCallRequest) returns (StartDirectCallResponse);
  rpc StartGroupCall(StartGroupCallRequest) returns (StartGroupCallResponse);
  rpc JoinCall(JoinCallRequest) returns (JoinCallResponse);
  rpc EndCall(EndCallRequest) returns (EndCallResponse);
}

message StartDirectCallRequest {
  string peer_user_id = 1;
}

message StartDirectCallResponse {
  CallSession call = 1;
  LiveKitJoin livekit = 2;
}

message StartGroupCallRequest {
  string room_id = 1;
}

message StartGroupCallResponse {
  CallSession call = 1;
  LiveKitJoin livekit = 2;
}

message JoinCallRequest {
  string call_session_id = 1;
}

message JoinCallResponse {
  CallSession call = 1;
  LiveKitJoin livekit = 2;
}

message LiveKitJoin {
  string room_name = 1;
  string participant_identity = 2;
  string token = 3;
  string url = 4;
}

message EndCallRequest {
  string call_session_id = 1;
}

message EndCallResponse {
  CallSession call = 1;
}
```

Create `proto/panda/meet/v1/recording.proto`:

```proto
syntax = "proto3";

package panda.meet.v1;

option go_package = "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1;meetv1";

import "panda/meet/v1/common.proto";

service RecordingService {
  rpc StartRecording(StartRecordingRequest) returns (StartRecordingResponse);
  rpc StopRecording(StopRecordingRequest) returns (StopRecordingResponse);
  rpc ListRecordings(ListRecordingsRequest) returns (ListRecordingsResponse);
  rpc GetRecordingPlaybackUrl(GetRecordingPlaybackUrlRequest) returns (GetRecordingPlaybackUrlResponse);
}

message StartRecordingRequest {
  string call_session_id = 1;
}

message StartRecordingResponse {
  Recording recording = 1;
}

message StopRecordingRequest {
  string recording_id = 1;
}

message StopRecordingResponse {
  Recording recording = 1;
}

message ListRecordingsRequest {
  string call_session_id = 1;
}

message ListRecordingsResponse {
  repeated Recording recordings = 1;
}

message GetRecordingPlaybackUrlRequest {
  string recording_id = 1;
}

message GetRecordingPlaybackUrlResponse {
  string url = 1;
}
```

- [ ] **Step 6: Run static contract tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/contracts'
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```powershell
rtk git add buf.yaml buf.gen.yaml proto apps/api/internal/platform/contracts
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add panda meet proto contracts"
```

Expected: one commit containing proto contracts and static contract tests.

## Task 2: Buf Tooling And Go Code Generation

**Files:**

- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`
- Modify: `Makefile`
- Generated: `apps/api/gen/**`

- [ ] **Step 1: Add Buf and ConnectRPC dependencies**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go get -tool github.com/bufbuild/buf/cmd/buf; go get connectrpc.com/connect google.golang.org/protobuf'
```

Expected: `apps/api/go.mod` contains a `tool github.com/bufbuild/buf/cmd/buf` entry and runtime dependencies for generated code.

- [ ] **Step 2: Update Makefile proto targets**

Modify `Makefile` so the generation targets include proto generation:

```makefile
.PHONY: panda-proto

panda-proto:
	cd $(PANDA_API_DIR) && $(GO) tool github.com/bufbuild/buf/cmd/buf generate ../.. --config ../../buf.yaml --template ../../buf.gen.yaml

panda-api-generate: panda-proto
	cd $(PANDA_API_DIR) && $(GO) generate ./ent
```

Keep existing `panda-api-test`, `panda-api-run`, `panda-api-tidy`, `panda-seed`, `panda-compose-config`, and `panda-smoke` targets.

- [ ] **Step 3: Generate Go contract code**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go tool github.com/bufbuild/buf/cmd/buf generate ../.. --config ../../buf.yaml --template ../../buf.gen.yaml'
```

Expected:

- `apps/api/gen/panda/meet/v1/*.pb.go` exists.
- `apps/api/gen/panda/meet/v1/meetv1connect/*.connect.go` exists.

- [ ] **Step 4: Run contract generation checks**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./gen/... ./internal/platform/contracts; go mod tidy'
```

Expected: generated packages compile and module files are tidy.

- [ ] **Step 5: Commit**

Run:

```powershell
rtk git add Makefile apps/api/go.mod apps/api/go.sum apps/api/gen
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: generate connectrpc contracts"
```

Expected: one commit containing codegen tooling and generated Go contract code.

## Task 3: AuthService ConnectRPC Handler

**Files:**

- Create: `apps/api/internal/modules/auth/rpc.go`
- Create: `apps/api/internal/modules/auth/rpc_test.go`

- [ ] **Step 1: Write the failing ConnectRPC auth tests**

Create `apps/api/internal/modules/auth/rpc_test.go`:

```go
package auth

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestRPCLoginReturnsSessionWithoutPasswordHash(t *testing.T) {
	user := testUser()
	service := &fakeAuthService{session: Session{
		AccessToken: "access", RefreshToken: "refresh", User: user,
	}}
	server := newAuthRPCServer(t, service, testTokenMaker(t))
	client := meetv1connect.NewAuthServiceClient(server.Client(), server.URL)

	resp, err := client.Login(context.Background(), connect.NewRequest(&meetv1.LoginRequest{
		WorkspaceId: user.WorkspaceID.String(),
		Email:       user.Email,
		Password:    "secret",
	}))
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if service.loginInput.WorkspaceID != user.WorkspaceID || service.loginInput.Email != user.Email {
		t.Fatalf("login input = %+v, want workspace/email from request", service.loginInput)
	}
	if resp.Msg.Session == nil {
		t.Fatal("session is nil")
	}
	if resp.Msg.Session.AccessToken != "access" || resp.Msg.Session.RefreshToken != "refresh" {
		t.Fatalf("session = %+v", resp.Msg.Session)
	}
	if resp.Msg.Session.User == nil || resp.Msg.Session.User.Email != user.Email || resp.Msg.Session.User.DisplayName != user.DisplayName {
		t.Fatalf("user = %+v, want safe auth user", resp.Msg.Session.User)
	}
}

func TestRPCMeUsesBearerAccessToken(t *testing.T) {
	user := testUser()
	tokenMaker := testTokenMaker(t)
	token, err := tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID: user.ID.String(), WorkspaceID: user.WorkspaceID.String(), Email: user.Email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	service := &fakeAuthService{user: user}
	server := newAuthRPCServer(t, service, tokenMaker)
	client := meetv1connect.NewAuthServiceClient(server.Client(), server.URL)
	req := connect.NewRequest(&meetv1.MeRequest{})
	req.Header().Set("Authorization", "Bearer "+token)

	resp, err := client.Me(context.Background(), req)
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if service.meUserID != user.ID {
		t.Fatalf("me user id = %s, want %s", service.meUserID, user.ID)
	}
	if resp.Msg.User == nil {
		t.Fatal("user is nil")
	}
	gotUser := resp.Msg.User
	if gotUser.Email != user.Email {
		t.Fatalf("email = %q, want %q", gotUser.Email, user.Email)
	}
}

func TestRPCMapsAuthErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "invalid credentials", err: ErrInvalidCredentials, code: connect.CodeUnauthenticated},
		{name: "invalid refresh", err: ErrInvalidRefreshToken, code: connect.CodeUnauthenticated},
		{name: "unauthorized", err: ErrUnauthorized, code: connect.CodeUnauthenticated},
		{name: "not found", err: ErrUserNotFound, code: connect.CodeNotFound},
		{name: "internal", err: errors.New("boom"), code: connect.CodeInternal},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			server := newAuthRPCServer(t, &fakeAuthService{err: tt.err}, testTokenMaker(t))
			client := meetv1connect.NewAuthServiceClient(server.Client(), server.URL)
			_, err := client.RefreshToken(context.Background(), connect.NewRequest(&meetv1.RefreshTokenRequest{RefreshToken: "old"}))
			if connect.CodeOf(err) != tt.code {
				t.Fatalf("RefreshToken() code = %s, want %s (err %v)", connect.CodeOf(err), tt.code, err)
			}
		})
	}
}

func newAuthRPCServer(t *testing.T, service authService, tokenMaker *platformauth.TokenMaker) *httptest.Server {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	return httptest.NewServer(mux)
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/auth'
```

Expected: FAIL because `NewRPCHandler` does not exist.

- [ ] **Step 3: Implement AuthService RPC adapter**

Create `apps/api/internal/modules/auth/rpc.go`:

```go
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type rpcHandler struct {
	service    authService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC AuthService handler and route pattern.
func NewRPCHandler(service authService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilAuthService(service) {
		return "", nil, errors.New("auth rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("auth rpc token maker is nil")
	}
	path, handler := meetv1connect.NewAuthServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) Login(ctx context.Context, req *connect.Request[meetv1.LoginRequest]) (*connect.Response[meetv1.LoginResponse], error) {
	workspaceID, err := uuid.Parse(req.Msg.WorkspaceId)
	if err != nil || strings.TrimSpace(req.Msg.Email) == "" || req.Msg.Password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	session, err := h.service.Login(ctx, LoginInput{
		WorkspaceID: workspaceID,
		Email:       req.Msg.Email,
		Password:    req.Msg.Password,
	})
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.LoginResponse{Session: newRPCSession(session)}), nil
}

func (h *rpcHandler) RefreshToken(ctx context.Context, req *connect.Request[meetv1.RefreshTokenRequest]) (*connect.Response[meetv1.RefreshTokenResponse], error) {
	if strings.TrimSpace(req.Msg.RefreshToken) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	session, err := h.service.Refresh(ctx, req.Msg.RefreshToken)
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.RefreshTokenResponse{Session: newRPCSession(session)}), nil
}

func (h *rpcHandler) Logout(ctx context.Context, req *connect.Request[meetv1.LogoutRequest]) (*connect.Response[meetv1.LogoutResponse], error) {
	if strings.TrimSpace(req.Msg.RefreshToken) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	if err := h.service.Logout(ctx, req.Msg.RefreshToken); err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.LogoutResponse{}), nil
}

func (h *rpcHandler) Me(ctx context.Context, req *connect.Request[meetv1.MeRequest]) (*connect.Response[meetv1.MeResponse], error) {
	rawToken, ok := bearerToken(req.Header().Get("Authorization"))
	if !ok {
		return nil, mapRPCError(ErrUnauthorized)
	}
	claims, err := h.tokenMaker.VerifyAccessToken(rawToken)
	if err != nil {
		return nil, mapRPCError(ErrUnauthorized)
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, mapRPCError(ErrUnauthorized)
	}
	user, err := h.service.Me(ctx, userID)
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.MeResponse{User: newRPCUser(user)}), nil
}

func newRPCSession(session Session) *meetv1.Session {
	return &meetv1.Session{
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		User:         newRPCUser(session.User),
	}
}

func newRPCUser(user User) *meetv1.User {
	return &meetv1.User{
		Id:          user.ID.String(),
		WorkspaceId: user.WorkspaceID.String(),
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		Active:      user.Active,
	}
}

func mapRPCError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrUnauthorized):
		return connect.NewError(connect.CodeUnauthenticated, err)
	case errors.Is(err, ErrUserNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	default:
		return connect.NewError(connect.CodeInternal, err)
	}
}
```

- [ ] **Step 4: Run auth RPC tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/auth'
```

Expected: PASS.

- [ ] **Step 5: Commit**

Run:

```powershell
rtk git add apps/api/internal/modules/auth/rpc.go apps/api/internal/modules/auth/rpc_test.go
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add auth connectrpc handler"
```

Expected: one commit containing the auth ConnectRPC adapter and tests.

## Task 4: Runtime Mount, Smoke, And Docs

**Files:**

- Modify: `apps/api/internal/app/app.go`
- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_test.go`
- Modify: `scripts/panda-smoke.ps1`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] **Step 1: Write app composition/router tests**

Add tests in `apps/api/internal/app/app_composition_test.go` that prove:

```go
func TestComposeAppMountsAuthRPCHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	rpcCalled := false

	router, cleanup, err := composeApp(context.Background(), testConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
		newAuthRPCHandler: func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
			return "/panda.meet.v1.AuthService/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				rpcCalled = true
				w.WriteHeader(http.StatusNoContent)
			}), nil
		},
	})
	if err != nil {
		t.Fatalf("composeApp() error = %v", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			t.Fatalf("cleanup() error = %v", err)
		}
	}()

	req := httptest.NewRequest(http.MethodPost, "/panda.meet.v1.AuthService/Login", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !rpcCalled {
		t.Fatalf("rpc status = %d called = %v, want 204 and called", rec.Code, rpcCalled)
	}
}
```

- [ ] **Step 2: Run app tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/app'
```

Expected: FAIL because runtime deps do not yet include `newAuthRPCHandler` and router does not mount it.

- [ ] **Step 3: Mount the AuthService RPC handler**

Modify `apps/api/internal/app/app.go`:

```go
type routerDeps struct {
	authHandler    http.Handler
	authRPCPath    string
	authRPCHandler http.Handler
}

func WithAuthRPCHandler(path string, handler http.Handler) RouterOption {
	return func(deps *routerDeps) {
		deps.authRPCPath = path
		deps.authRPCHandler = handler
	}
}
```

In `NewRouter`, mount it before health endpoints:

```go
if deps.authRPCPath != "" && deps.authRPCHandler != nil {
	mux.Handle(deps.authRPCPath, deps.authRPCHandler)
}
```

Modify `apps/api/internal/app/app_composition.go`:

```go
type runtimeDeps struct {
	openDatabase      func(context.Context, database.Config) (appDatabase, error)
	newAuthHandler    func(*authmodule.Service, *platformauth.TokenMaker) (http.Handler, error)
	newAuthRPCHandler func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
}
```

Default `newAuthRPCHandler` to `authmodule.NewRPCHandler`, create it after the JSON auth handler, and return:

```go
return NewRouter(
	cfg,
	logger,
	WithAuthHandler(authHandler),
	WithAuthRPCHandler(authRPCPath, authRPCHandler),
), cleanup, nil
```

- [ ] **Step 4: Extend smoke script and runbook**

In `scripts/panda-smoke.ps1`, when `PANDA_SMOKE_AUTH=1`, call the ConnectRPC login endpoint after the existing JSON login succeeds:

```powershell
$rpcLogin = Invoke-RestMethod -Method Post -Uri "$baseUrl/panda.meet.v1.AuthService/Login" -ContentType "application/json" -Body (@{
  workspaceId = $workspaceId
  email = "alice@panda.test"
  password = "PandaMeet123!"
} | ConvertTo-Json)
Assert-NonEmpty $rpcLogin.session.accessToken "connectrpc access token"
Assert-NonEmpty $rpcLogin.session.refreshToken "connectrpc refresh token"
```

Use the script's existing assertion helper style.

In `docs/panda-meet/foundation-runbook.md`, add:

```markdown
## Proto And ConnectRPC

Generate typed Go contracts:

```powershell
rtk make panda-proto
```

The AuthService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.AuthService/Login
POST /panda.meet.v1.AuthService/RefreshToken
POST /panda.meet.v1.AuthService/Logout
POST /panda.meet.v1.AuthService/Me
```

The existing `/api/auth/*` JSON endpoints remain available during the MVP build so simple smoke scripts and the first web demo can use either path.
```

Update the current-slice paragraph so it no longer says the slice stops before ConnectRPC.

- [ ] **Step 5: Run runtime tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/app ./internal/modules/auth'
```

Expected: PASS.

- [ ] **Step 6: Commit**

Run:

```powershell
rtk git add apps/api/internal/app scripts/panda-smoke.ps1 docs/panda-meet/foundation-runbook.md
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: mount auth connectrpc runtime"
```

Expected: one commit containing runtime mount, smoke, and docs.

## Final Verification

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go tool github.com/bufbuild/buf/cmd/buf generate ../.. --config ../../buf.yaml --template ../../buf.gen.yaml; go generate ./ent; go test -count=1 ./...; go vet ./...; go mod tidy -diff'
rtk powershell -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check; git status --short --branch'
```

Expected:

- Buf generation is idempotent.
- Ent generation is idempotent.
- All Go packages pass tests.
- `go vet` passes.
- Module files are tidy.
- Smoke script parses.
- No whitespace errors.
- Working tree is clean.

Docker/Postgres runtime smoke remains optional until Docker is installed or exposed on PATH.
