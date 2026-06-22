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

func TestRPCResponsesUsePerRPCWrappers(t *testing.T) {
	root := repoRoot(t)
	cases := map[string][]string{
		"auth.proto": {
			"rpc Login(LoginRequest) returns (LoginResponse);",
			"rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);",
			"rpc Me(MeRequest) returns (MeResponse);",
			"message LoginResponse",
			"message RefreshTokenResponse",
			"message MeResponse",
		},
		"room.proto": {
			"rpc CreateDirectRoom(CreateDirectRoomRequest) returns (CreateDirectRoomResponse);",
			"rpc CreateGroupRoom(CreateGroupRoomRequest) returns (CreateGroupRoomResponse);",
			"rpc GetRoom(GetRoomRequest) returns (GetRoomResponse);",
			"message CreateDirectRoomResponse",
			"message CreateGroupRoomResponse",
			"message GetRoomResponse",
		},
		"chat.proto": {
			"rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);",
			"message SendMessageResponse",
		},
		"call.proto": {
			"rpc StartDirectCall(StartDirectCallRequest) returns (StartDirectCallResponse);",
			"rpc StartGroupCall(StartGroupCallRequest) returns (StartGroupCallResponse);",
			"rpc JoinCall(JoinCallRequest) returns (JoinCallResponse);",
			"message StartDirectCallResponse",
			"message StartGroupCallResponse",
			"message JoinCallResponse",
		},
		"recording.proto": {
			"rpc StartRecording(StartRecordingRequest) returns (StartRecordingResponse);",
			"rpc StopRecording(StopRecordingRequest) returns (StopRecordingResponse);",
			"message StartRecordingResponse",
			"message StopRecordingResponse",
		},
	}
	for name, fragments := range cases {
		body := readProto(t, root, name)
		for _, fragment := range fragments {
			if !strings.Contains(body, fragment) {
				t.Fatalf("%s missing per-RPC response wrapper fragment %q", name, fragment)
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
