import type { FormEvent } from "react";
import { useEffect, useMemo, useState } from "react";
import {
  createDirectRoom,
  createGroupRoom,
  listMembers,
  listMessages,
  listRooms,
  login,
  sendMessage,
  wsBaseUrl,
} from "./api";
import { demoPassword, demoWorkspaceID } from "./demoConstants";
import type { ChatEvent, ChatMessage, Member, Room, Session } from "./types";
import { upsertMessage } from "./uiFormat";

export function useWorkspaceDemo() {
  const [session, setSession] = useState<Session | null>(null);
  const [workspaceId, setWorkspaceId] = useState(demoWorkspaceID);
  const [email, setEmail] = useState("alice@panda.test");
  const [password, setPassword] = useState(demoPassword);
  const [members, setMembers] = useState<Member[]>([]);
  const [rooms, setRooms] = useState<Room[]>([]);
  const [selectedRoomID, setSelectedRoomID] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [messageBody, setMessageBody] = useState("");
  const [groupName, setGroupName] = useState("Team sync");
  const [selectedMemberIDs, setSelectedMemberIDs] = useState<string[]>([]);
  const [status, setStatus] = useState("Idle");
  const [error, setError] = useState("");
  const [realtimeNonce, setRealtimeNonce] = useState(0);

  const token = session?.accessToken ?? "";
  const selectedRoom = useMemo(() => rooms.find((room) => room.id === selectedRoomID) ?? null, [rooms, selectedRoomID]);
  const peers = useMemo(() => members.filter((member) => member.user.id !== session?.user.id), [members, session]);

  useEffect(() => {
    if (!token) return;
    void refreshWorkspace(token);
    const socket = new WebSocket(`${wsBaseUrl()}/ws?access_token=${encodeURIComponent(token)}`);
    socket.onopen = () => setStatus("Realtime connected");
    socket.onclose = () => setStatus("Realtime closed");
    socket.onerror = () => setStatus("Realtime error");
    socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data) as ChatEvent;
        if (payload.type === "chat.message.created") {
          setMessages((current) => upsertMessage(current, payload.message));
        }
      } catch {
        setStatus("Realtime event parse failed");
      }
    };
    return () => socket.close();
  }, [token, realtimeNonce]);

  async function refreshWorkspace(accessToken = token) {
    if (!accessToken) return;
    setError("");
    try {
      const [nextMembers, nextRooms] = await Promise.all([listMembers(accessToken), listRooms(accessToken)]);
      const nextSelectedID = nextRooms.some((room) => room.id === selectedRoomID) ? selectedRoomID : nextRooms[0]?.id || "";
      setMembers(nextMembers);
      setRooms(nextRooms);
      setSelectedRoomID(nextSelectedID);
      setMessages(nextSelectedID ? await listMessages(accessToken, nextSelectedID) : []);
    } catch (err) {
      showError(err);
    }
  }

  async function loginToWorkspace(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    try {
      const nextSession = await login(workspaceId, email, password);
      setSession(nextSession);
      setStatus(`Signed in as ${nextSession.user.displayName}`);
    } catch (err) {
      showError(err);
    }
  }

  async function openRoom(room: Room) {
    setSelectedRoomID(room.id);
    setError("");
    try {
      setMessages(await listMessages(token, room.id));
    } catch (err) {
      showError(err);
    }
  }

  async function sendCurrentMessage(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedRoom || !messageBody.trim()) return;
    setError("");
    try {
      const message = await sendMessage(token, selectedRoom.id, messageBody);
      setMessages((current) => upsertMessage(current, message));
      setMessageBody("");
    } catch (err) {
      showError(err);
    }
  }

  async function createDirectChat(peerID: string) {
    setError("");
    try {
      const room = await createDirectRoom(token, peerID);
      await refreshWorkspace();
      await openRoom(room);
      setRealtimeNonce((current) => current + 1);
    } catch (err) {
      showError(err);
    }
  }

  async function createGroupChat() {
    if (selectedMemberIDs.length === 0) return;
    setError("");
    try {
      const room = await createGroupRoom(token, groupName, selectedMemberIDs);
      setSelectedMemberIDs([]);
      await refreshWorkspace();
      await openRoom(room);
      setRealtimeNonce((current) => current + 1);
    } catch (err) {
      showError(err);
    }
  }

  function resetWorkspace() {
    setSession(null);
    setMembers([]);
    setRooms([]);
    setMessages([]);
    setSelectedRoomID("");
    setStatus("Idle");
    setError("");
  }

  function showError(err: unknown) {
    setError(err instanceof Error ? err.message : "Something went wrong");
  }

  return {
    session,
    workspaceId,
    email,
    password,
    members,
    rooms,
    selectedRoomID,
    selectedRoom,
    messages,
    messageBody,
    groupName,
    selectedMemberIDs,
    peers,
    status,
    error,
    token,
    setWorkspaceId,
    setEmail,
    setPassword,
    setMessageBody,
    setGroupName,
    setSelectedMemberIDs,
    setStatus,
    showError,
    refreshWorkspace,
    loginToWorkspace,
    openRoom,
    sendCurrentMessage,
    createDirectChat,
    createGroupChat,
    resetWorkspace,
  };
}
