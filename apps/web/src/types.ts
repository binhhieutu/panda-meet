export type User = {
  id: string;
  workspaceId: string;
  email: string;
  displayName: string;
  role: string;
};

export type Member = {
  user: User;
  presence?: string;
};

export type Room = {
  id: string;
  workspaceId: string;
  name: string;
  type: "ROOM_TYPE_DIRECT" | "ROOM_TYPE_GROUP" | number;
  createdBy: string;
  createdAt: string;
};

export type ChatMessage = {
  id: string;
  workspaceId: string;
  roomId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type CallSession = {
  id: string;
  workspaceId: string;
  roomId: string;
  livekitRoomName: string;
  type: string | number;
  status: string | number;
  startedBy: string;
  startedAt: string;
  endedAt?: string;
};

export type LiveKitJoin = {
  roomName: string;
  participantIdentity: string;
  token: string;
  url: string;
};

export type Recording = {
  id: string;
  workspaceId: string;
  callSessionId: string;
  egressId: string;
  status: string | number;
  objectKey: string;
  startedBy: string;
  startedAt: string;
  endedAt?: string;
  durationSeconds?: number;
};

export type ChatEvent = {
  type: "chat.message.created";
  workspaceId: string;
  roomId: string;
  message: ChatMessage;
};

export type Session = {
  accessToken: string;
  refreshToken: string;
  user: User;
};
