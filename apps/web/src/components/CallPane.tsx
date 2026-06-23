import { Mic, MicOff, Phone, PhoneCall, Radio, Square, Video } from "lucide-react";
import type { CallSession, LiveKitJoin, Recording, Room } from "../types";
import type { LiveKitCallControls } from "../useLiveKitCall";
import { isRecordingCompleted } from "../uiFormat";

type CallPaneProps = {
  selectedRoom: Room | null;
  callIDInput: string;
  activeCall: CallSession | null;
  joinPayload: LiveKitJoin | null;
  recording: Recording | null;
  playbackUrl: string;
  livekit: LiveKitCallControls;
  onCallIDInputChange: (value: string) => void;
  onStartGroupCall: () => void;
  onJoinCall: () => void;
  onEndCall: () => void;
  onStartRecording: () => void;
  onStopRecording: () => void;
};

export function CallPane({
  selectedRoom,
  callIDInput,
  activeCall,
  joinPayload,
  recording,
  playbackUrl,
  livekit,
  onCallIDInputChange,
  onStartGroupCall,
  onJoinCall,
  onEndCall,
  onStartRecording,
  onStopRecording,
}: CallPaneProps) {
  return (
    <aside className="call-pane">
      <section>
        <h2>
          <Video size={18} /> Call
        </h2>
        <button className="primary" disabled={!selectedRoom} onClick={onStartGroupCall}>
          <Phone size={17} /> Start room
        </button>
        <label>
          Call ID
          <input value={callIDInput} onChange={(event) => onCallIDInputChange(event.target.value)} />
        </label>
        <button onClick={onJoinCall}>
          <PhoneCall size={17} /> Join
        </button>
        {joinPayload && (
          <div className="runtime-box">
            <strong>{joinPayload.roomName}</strong>
            <span>{joinPayload.participantIdentity}</span>
            <button className="primary" disabled={livekit.connected} onClick={() => livekit.connect(joinPayload)}>
              <Radio size={17} /> Connect
            </button>
          </div>
        )}
        {livekit.connected && (
          <div className="runtime-box">
            <strong>LiveKit connected</strong>
            <span>{livekit.participants.length} participant(s)</span>
            <button onClick={livekit.toggleMic}>
              {livekit.micEnabled ? <MicOff size={17} /> : <Mic size={17} />}
              {livekit.micEnabled ? "Mute" : "Mic"}
            </button>
            <button className="danger" onClick={livekit.disconnect}>
              <Square size={17} /> Disconnect
            </button>
          </div>
        )}
        {activeCall && (
          <button className="danger" onClick={onEndCall}>
            <Square size={17} /> End call
          </button>
        )}
        {livekit.error && <p className="error-line">{livekit.error}</p>}
      </section>

      <section>
        <h2>
          <Radio size={18} /> Recording
        </h2>
        <button className="primary" disabled={!activeCall || !!recording} onClick={onStartRecording}>
          <Radio size={17} /> Start
        </button>
        <button disabled={!recording || isRecordingCompleted(recording.status)} onClick={onStopRecording}>
          <Square size={17} /> Stop
        </button>
        {recording && (
          <div className="runtime-box">
            <strong>{recording.status}</strong>
            <span>{recording.objectKey || recording.id}</span>
          </div>
        )}
        {playbackUrl && (
          <a className="playback" href={playbackUrl} target="_blank" rel="noreferrer">
            Playback
          </a>
        )}
      </section>
    </aside>
  );
}
