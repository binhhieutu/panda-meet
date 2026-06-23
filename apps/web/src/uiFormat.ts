import type { ChatMessage, Member } from "./types";

export function upsertMessage(messages: ChatMessage[], message: ChatMessage) {
  if (messages.some((current) => current.id === message.id)) return messages;
  return [...messages, message].sort((left, right) => left.createdAt.localeCompare(right.createdAt));
}

export function toggle(values: string[], value: string) {
  return values.includes(value) ? values.filter((item) => item !== value) : [...values, value];
}

export function initials(name: string) {
  return name
    .split(" ")
    .map((part) => part[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();
}

export function displayName(members: Member[], userID: string, fallback: { id: string; displayName: string }) {
  if (fallback.id === userID) return fallback.displayName;
  return members.find((member) => member.user.id === userID)?.user.displayName ?? "Member";
}

export function formatTime(value: string) {
  return new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" }).format(new Date(value));
}

export function isRecordingCompleted(status: string | number) {
  return status === "RECORDING_STATUS_COMPLETED" || status === 3;
}
