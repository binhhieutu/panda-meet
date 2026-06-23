import { LogOut, MessageCircle, PhoneCall, RefreshCw, Users } from "lucide-react";
import type { Member, Session } from "../types";
import { initials, toggle } from "../uiFormat";

type SidebarProps = {
  session: Session;
  peers: Member[];
  groupName: string;
  selectedMemberIDs: string[];
  onRefresh: () => void;
  onGroupNameChange: (value: string) => void;
  onSelectedMemberIDsChange: (value: string[]) => void;
  onDirectRoom: (peerID: string) => void;
  onDirectCall: (peerID: string) => void;
  onGroupRoom: () => void;
  onLogout: () => void;
};

export function Sidebar({
  session,
  peers,
  groupName,
  selectedMemberIDs,
  onRefresh,
  onGroupNameChange,
  onSelectedMemberIDsChange,
  onDirectRoom,
  onDirectCall,
  onGroupRoom,
  onLogout,
}: SidebarProps) {
  return (
    <aside className="sidebar">
      <div className="brand-row compact">
        <div className="brand-mark">PM</div>
        <div>
          <h1>Panda Meet</h1>
          <span>{session.user.displayName}</span>
        </div>
      </div>
      <button className="ghost" onClick={onRefresh}>
        <RefreshCw size={17} /> Refresh
      </button>
      <section>
        <h2>
          <Users size={17} /> Members
        </h2>
        <div className="list">
          {peers.map((member) => (
            <div className="member-row" key={member.user.id}>
              <div className="avatar">{initials(member.user.displayName)}</div>
              <div className="row-text">
                <strong>{member.user.displayName}</strong>
                <span>{member.user.email}</span>
              </div>
              <button title="Open direct room" onClick={() => onDirectRoom(member.user.id)}>
                <MessageCircle size={16} />
              </button>
              <button title="Start direct call" onClick={() => onDirectCall(member.user.id)}>
                <PhoneCall size={16} />
              </button>
            </div>
          ))}
        </div>
      </section>
      <section>
        <h2>
          <Users size={17} /> Group
        </h2>
        <input value={groupName} onChange={(event) => onGroupNameChange(event.target.value)} />
        <div className="checks">
          {peers.map((member) => (
            <label key={member.user.id}>
              <input
                type="checkbox"
                checked={selectedMemberIDs.includes(member.user.id)}
                onChange={() => onSelectedMemberIDsChange(toggle(selectedMemberIDs, member.user.id))}
              />
              {member.user.displayName}
            </label>
          ))}
        </div>
        <button className="primary" onClick={onGroupRoom}>
          <Users size={17} /> Create
        </button>
      </section>
      <button className="ghost danger" onClick={onLogout}>
        <LogOut size={17} /> Logout
      </button>
    </aside>
  );
}
