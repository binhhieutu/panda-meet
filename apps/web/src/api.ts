import type { CallSession, ChatMessage, LiveKitJoin, Member, Recording, Room, Session } from "./types";

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
  ) {
    super(message);
  }
}

export function apiBaseUrl() {
  return (import.meta.env.VITE_PANDA_API_URL || "").trim().replace(/\/$/, "");
}

export function wsBaseUrl() {
  const baseUrl = apiBaseUrl();
  if (baseUrl) return baseUrl.replace(/^http/, "ws");
  if (typeof window === "undefined") return "";
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${protocol}//${window.location.host}`;
}

async function rpc<TResponse>(path: string, body: unknown, token?: string): Promise<TResponse> {
  const response = await fetch(`${apiBaseUrl()}${path}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(body ?? {}),
  });
  if (!response.ok) {
    const text = await response.text();
    throw new ApiError(text || response.statusText, response.status);
  }
  return (await response.json()) as TResponse;
}

export async function login(workspaceId: string, email: string, password: string): Promise<Session> {
  const data = await rpc<{ session: Session }>("/panda.meet.v1.AuthService/Login", {
    workspaceId,
    email,
    password,
  });
  return data.session;
}

export async function listMembers(token: string) {
  return (await rpc<{ members: Member[] }>("/panda.meet.v1.MemberService/ListMembers", {}, token)).members ?? [];
}

export async function listRooms(token: string) {
  return (await rpc<{ rooms: Room[] }>("/panda.meet.v1.RoomService/ListRooms", {}, token)).rooms ?? [];
}

export async function createDirectRoom(token: string, peerUserId: string) {
  return (await rpc<{ room: Room }>("/panda.meet.v1.RoomService/CreateDirectRoom", { peerUserId }, token)).room;
}

export async function createGroupRoom(token: string, name: string, memberUserIds: string[]) {
  return (await rpc<{ room: Room }>("/panda.meet.v1.RoomService/CreateGroupRoom", { name, memberUserIds }, token)).room;
}

export async function listMessages(token: string, roomId: string) {
  const data = await rpc<{ messages: ChatMessage[] }>("/panda.meet.v1.ChatService/ListMessages", { roomId }, token);
  return data.messages ?? [];
}

export async function sendMessage(token: string, roomId: string, body: string) {
  return (await rpc<{ message: ChatMessage }>("/panda.meet.v1.ChatService/SendMessage", { roomId, body }, token)).message;
}

export async function startDirectCall(token: string, peerUserId: string) {
  return rpc<{ call: CallSession; livekit: LiveKitJoin }>("/panda.meet.v1.CallService/StartDirectCall", { peerUserId }, token);
}

export async function startGroupCall(token: string, roomId: string) {
  return rpc<{ call: CallSession; livekit: LiveKitJoin }>("/panda.meet.v1.CallService/StartGroupCall", { roomId }, token);
}

export async function joinCall(token: string, callSessionId: string) {
  return rpc<{ call: CallSession; livekit: LiveKitJoin }>("/panda.meet.v1.CallService/JoinCall", { callSessionId }, token);
}

export async function endCall(token: string, callSessionId: string) {
  return (await rpc<{ call: CallSession }>("/panda.meet.v1.CallService/EndCall", { callSessionId }, token)).call;
}

export async function startRecording(token: string, callSessionId: string) {
  return (await rpc<{ recording: Recording }>("/panda.meet.v1.RecordingService/StartRecording", { callSessionId }, token)).recording;
}

export async function stopRecording(token: string, recordingId: string) {
  return (await rpc<{ recording: Recording }>("/panda.meet.v1.RecordingService/StopRecording", { recordingId }, token)).recording;
}

export async function getRecordingPlaybackUrl(token: string, recordingId: string) {
  return (await rpc<{ url: string }>("/panda.meet.v1.RecordingService/GetRecordingPlaybackUrl", { recordingId }, token)).url;
}
