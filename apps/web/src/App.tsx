import { CallPane } from "./components/CallPane";
import { LoginPanel } from "./components/LoginPanel";
import { RoomPane } from "./components/RoomPane";
import { Sidebar } from "./components/Sidebar";
import { useCallDemo } from "./useCallDemo";
import { useWorkspaceDemo } from "./useWorkspaceDemo";

export function App() {
  const workspace = useWorkspaceDemo();
  const call = useCallDemo({
    token: workspace.token,
    setStatus: workspace.setStatus,
    showError: workspace.showError,
  });

  if (!workspace.session) {
    return (
      <LoginPanel
        workspaceId={workspace.workspaceId}
        email={workspace.email}
        password={workspace.password}
        error={workspace.error}
        onWorkspaceIdChange={workspace.setWorkspaceId}
        onEmailChange={workspace.setEmail}
        onPasswordChange={workspace.setPassword}
        onSubmit={workspace.loginToWorkspace}
      />
    );
  }

  return (
    <main className="app-shell">
      <Sidebar
        session={workspace.session}
        peers={workspace.peers}
        groupName={workspace.groupName}
        selectedMemberIDs={workspace.selectedMemberIDs}
        onRefresh={() => workspace.refreshWorkspace()}
        onGroupNameChange={workspace.setGroupName}
        onSelectedMemberIDsChange={workspace.setSelectedMemberIDs}
        onDirectRoom={workspace.createDirectChat}
        onDirectCall={call.startDirect}
        onGroupRoom={workspace.createGroupChat}
        onLogout={() => {
          call.disconnectCall();
          workspace.resetWorkspace();
        }}
      />
      <RoomPane
        rooms={workspace.rooms}
        selectedRoomID={workspace.selectedRoomID}
        selectedRoom={workspace.selectedRoom}
        messages={workspace.messages}
        members={workspace.members}
        user={workspace.session.user}
        status={workspace.status}
        error={workspace.error}
        messageBody={workspace.messageBody}
        onOpenRoom={workspace.openRoom}
        onMessageBodyChange={workspace.setMessageBody}
        onSendMessage={workspace.sendCurrentMessage}
      />
      <CallPane
        selectedRoom={workspace.selectedRoom}
        callIDInput={call.callIDInput}
        activeCall={call.activeCall}
        joinPayload={call.joinPayload}
        recording={call.recording}
        playbackUrl={call.playbackUrl}
        livekit={call.livekit}
        onCallIDInputChange={call.setCallIDInput}
        onStartGroupCall={() => workspace.selectedRoom && call.startGroup(workspace.selectedRoom.id)}
        onJoinCall={call.joinCurrentCall}
        onEndCall={call.endActiveCall}
        onStartRecording={call.startActiveRecording}
        onStopRecording={call.stopActiveRecording}
      />
    </main>
  );
}
