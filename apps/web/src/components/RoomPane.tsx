import type { FormEvent } from "react";
import { MessageCircle } from "lucide-react";
import type { ChatMessage, Member, Room, User } from "../types";
import { displayName, formatTime } from "../uiFormat";

type RoomPaneProps = {
  rooms: Room[];
  selectedRoomID: string;
  selectedRoom: Room | null;
  messages: ChatMessage[];
  members: Member[];
  user: User;
  status: string;
  error: string;
  messageBody: string;
  onOpenRoom: (room: Room) => void;
  onMessageBodyChange: (value: string) => void;
  onSendMessage: (event: FormEvent<HTMLFormElement>) => void;
};

export function RoomPane({
  rooms,
  selectedRoomID,
  selectedRoom,
  messages,
  members,
  user,
  status,
  error,
  messageBody,
  onOpenRoom,
  onMessageBodyChange,
  onSendMessage,
}: RoomPaneProps) {
  return (
    <section className="room-pane">
      <header className="pane-header">
        <div>
          <h2>Rooms</h2>
          <span>{status}</span>
        </div>
        {error && <strong className="error-pill">{error}</strong>}
      </header>
      <div className="room-tabs">
        {rooms.map((room) => (
          <button key={room.id} className={room.id === selectedRoomID ? "active" : ""} onClick={() => onOpenRoom(room)}>
            {room.name}
          </button>
        ))}
      </div>
      <div className="chat-list">
        {messages
          .filter((message) => message.roomId === selectedRoomID)
          .map((message) => (
            <article className={message.senderId === user.id ? "message mine" : "message"} key={message.id}>
              <div className="message-meta">
                <strong>{displayName(members, message.senderId, user)}</strong>
                <span>{formatTime(message.createdAt)}</span>
              </div>
              <p>{message.body}</p>
            </article>
          ))}
      </div>
      <form className="composer" onSubmit={onSendMessage}>
        <input
          value={messageBody}
          onChange={(event) => onMessageBodyChange(event.target.value)}
          placeholder={selectedRoom ? `Message ${selectedRoom.name}` : "Select a room"}
        />
        <button className="primary" type="submit" disabled={!selectedRoom}>
          <MessageCircle size={18} /> Send
        </button>
      </form>
    </section>
  );
}
