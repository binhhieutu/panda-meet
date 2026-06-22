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
