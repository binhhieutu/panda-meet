import { useCallback, useEffect, useMemo, useState } from "react";
import type { RemoteParticipant, Room as LiveKitRoom } from "livekit-client";
import type { LiveKitJoin } from "./types";

type Participant = {
  identity: string;
  name: string;
};

export function useLiveKitCall() {
  const [room, setRoom] = useState<LiveKitRoom | null>(null);
  const [participants, setParticipants] = useState<Participant[]>([]);
  const [connected, setConnected] = useState(false);
  const [micEnabled, setMicEnabled] = useState(false);
  const [error, setError] = useState("");

  const refreshParticipants = useCallback((nextRoom: LiveKitRoom | null) => {
    if (!nextRoom) {
      setParticipants([]);
      return;
    }
    const remote = Array.from(nextRoom.remoteParticipants.values()).map(mapParticipant);
    setParticipants([{ identity: nextRoom.localParticipant.identity, name: "You" }, ...remote]);
  }, []);

  const connect = useCallback(
    async (join: LiveKitJoin) => {
      setError("");
      const { Room, RoomEvent } = await import("livekit-client");
      const nextRoom = new Room();
      nextRoom.on(RoomEvent.ParticipantConnected, () => refreshParticipants(nextRoom));
      nextRoom.on(RoomEvent.ParticipantDisconnected, () => refreshParticipants(nextRoom));
      nextRoom.on(RoomEvent.Disconnected, () => {
        setConnected(false);
        setMicEnabled(false);
        refreshParticipants(null);
      });
      try {
        await nextRoom.connect(join.url, join.token);
        setRoom(nextRoom);
        setConnected(true);
        refreshParticipants(nextRoom);
      } catch (err) {
        setError(err instanceof Error ? err.message : "LiveKit connection failed");
        nextRoom.disconnect();
      }
    },
    [refreshParticipants],
  );

  const disconnect = useCallback(() => {
    room?.disconnect();
    setRoom(null);
    setConnected(false);
    setMicEnabled(false);
    setParticipants([]);
  }, [room]);

  const toggleMic = useCallback(async () => {
    if (!room) return;
    setError("");
    try {
      await room.localParticipant.setMicrophoneEnabled(!micEnabled);
      setMicEnabled(!micEnabled);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not toggle microphone");
    }
  }, [micEnabled, room]);

  useEffect(
    () => () => {
      room?.disconnect();
    },
    [room],
  );

  return useMemo(
    () => ({ connected, participants, micEnabled, error, connect, disconnect, toggleMic }),
    [connect, connected, disconnect, error, micEnabled, participants, toggleMic],
  );
}

export type LiveKitCallControls = ReturnType<typeof useLiveKitCall>;

function mapParticipant(participant: RemoteParticipant): Participant {
  return {
    identity: participant.identity,
    name: participant.name || participant.identity,
  };
}
