import { endCall, getRecordingPlaybackUrl, joinCall, startDirectCall, startGroupCall, startRecording, stopRecording } from "./api";
import type { CallSession, LiveKitJoin, Recording } from "./types";
import { useLiveKitCall } from "./useLiveKitCall";
import { useState } from "react";

type CallDemoOptions = {
  token: string;
  setStatus: (value: string) => void;
  showError: (err: unknown) => void;
};

export function useCallDemo({ token, setStatus, showError }: CallDemoOptions) {
  const [callIDInput, setCallIDInput] = useState("");
  const [activeCall, setActiveCall] = useState<CallSession | null>(null);
  const [joinPayload, setJoinPayload] = useState<LiveKitJoin | null>(null);
  const [recording, setRecording] = useState<Recording | null>(null);
  const [playbackUrl, setPlaybackUrl] = useState("");
  const livekit = useLiveKitCall();

  async function startDirect(peerID: string) {
    await acceptJoinResult(() => startDirectCall(token, peerID));
  }

  async function startGroup(roomID: string) {
    await acceptJoinResult(() => startGroupCall(token, roomID));
  }

  async function joinCurrentCall() {
    if (!callIDInput.trim()) return;
    await acceptJoinResult(() => joinCall(token, callIDInput.trim()));
  }

  async function acceptJoinResult(run: () => Promise<{ call: CallSession; livekit: LiveKitJoin }>) {
    try {
      const result = await run();
      setActiveCall(result.call);
      setJoinPayload(result.livekit);
      setCallIDInput(result.call.id);
      setRecording(null);
      setPlaybackUrl("");
      setStatus(`Call ready: ${result.call.id}`);
    } catch (err) {
      showError(err);
    }
  }

  async function endActiveCall() {
    if (!activeCall) return;
    try {
      await endCall(token, activeCall.id);
      livekit.disconnect();
      resetCall();
      setStatus("Call ended");
    } catch (err) {
      showError(err);
    }
  }

  async function startActiveRecording() {
    if (!activeCall) return;
    try {
      setRecording(await startRecording(token, activeCall.id));
      setStatus("Recording active");
    } catch (err) {
      showError(err);
    }
  }

  async function stopActiveRecording() {
    if (!recording) return;
    try {
      const stopped = await stopRecording(token, recording.id);
      setRecording(stopped);
      setPlaybackUrl(await getRecordingPlaybackUrl(token, stopped.id));
      setStatus("Recording completed");
    } catch (err) {
      showError(err);
    }
  }

  function resetCall() {
    setActiveCall(null);
    setJoinPayload(null);
    setRecording(null);
    setPlaybackUrl("");
  }

  function disconnectCall() {
    livekit.disconnect();
    resetCall();
  }

  return {
    callIDInput,
    activeCall,
    joinPayload,
    recording,
    playbackUrl,
    livekit,
    setCallIDInput,
    startDirect,
    startGroup,
    joinCurrentCall,
    endActiveCall,
    startActiveRecording,
    stopActiveRecording,
    disconnectCall,
  };
}
