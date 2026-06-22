CREATE TABLE workspaces (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX workspace_slug ON workspaces (slug);

CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    avatar_url TEXT NULL,
    role TEXT NOT NULL DEFAULT 'member',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL,
    workspace_id UUID NOT NULL,
    CONSTRAINT users_workspaces_users FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION,
    CONSTRAINT users_role_check CHECK (role IN ('owner', 'admin', 'member'))
);

CREATE UNIQUE INDEX user_workspace_id_email ON users (workspace_id, email);

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    token_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL,
    replaced_by_token_id UUID NULL,
    user_id UUID NOT NULL,
    CONSTRAINT refresh_tokens_refresh_tokens_replacement_token FOREIGN KEY (replaced_by_token_id) REFERENCES refresh_tokens (id) ON DELETE SET NULL,
    CONSTRAINT refresh_tokens_users_refresh_tokens FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION
);

CREATE UNIQUE INDEX refresh_tokens_token_hash_key ON refresh_tokens (token_hash);
CREATE UNIQUE INDEX refresh_tokens_replaced_by_token_id_key ON refresh_tokens (replaced_by_token_id);

CREATE TABLE rooms (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    created_by UUID NOT NULL,
    workspace_id UUID NOT NULL,
    CONSTRAINT rooms_users_created_rooms FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT rooms_workspaces_rooms FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION,
    CONSTRAINT rooms_type_check CHECK (type IN ('direct', 'group'))
);

CREATE TABLE room_members (
    id UUID PRIMARY KEY,
    role TEXT NOT NULL DEFAULT 'member',
    joined_at TIMESTAMPTZ NOT NULL,
    room_id UUID NOT NULL,
    user_id UUID NOT NULL,
    CONSTRAINT room_members_rooms_room_members FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION,
    CONSTRAINT room_members_users_room_members FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT room_members_role_check CHECK (role IN ('owner', 'admin', 'member'))
);

CREATE UNIQUE INDEX roommember_room_id_user_id ON room_members (room_id, user_id);

CREATE TABLE messages (
    id UUID PRIMARY KEY,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    edited_at TIMESTAMPTZ NULL,
    deleted_at TIMESTAMPTZ NULL,
    room_id UUID NOT NULL,
    sender_id UUID NOT NULL,
    workspace_id UUID NOT NULL,
    CONSTRAINT messages_rooms_messages FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION,
    CONSTRAINT messages_users_sent_messages FOREIGN KEY (sender_id) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT messages_workspaces_messages FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION
);

CREATE INDEX message_workspace_id_room_id_created_at ON messages (workspace_id, room_id, created_at);

CREATE TABLE call_sessions (
    id UUID PRIMARY KEY,
    livekit_room_name TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ NULL,
    room_id UUID NOT NULL,
    started_by UUID NOT NULL,
    workspace_id UUID NOT NULL,
    CONSTRAINT call_sessions_rooms_call_sessions FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION,
    CONSTRAINT call_sessions_users_started_call_sessions FOREIGN KEY (started_by) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT call_sessions_workspaces_call_sessions FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION,
    CONSTRAINT call_sessions_status_check CHECK (status IN ('active', 'ended')),
    CONSTRAINT call_sessions_type_check CHECK (type IN ('direct', 'group'))
);

CREATE INDEX callsession_workspace_id_room_id_status ON call_sessions (workspace_id, room_id, status);

CREATE TABLE call_participants (
    id UUID PRIMARY KEY,
    livekit_identity TEXT NOT NULL,
    status TEXT NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL,
    left_at TIMESTAMPTZ NULL,
    call_session_id UUID NOT NULL,
    user_id UUID NOT NULL,
    CONSTRAINT call_participants_call_sessions_participants FOREIGN KEY (call_session_id) REFERENCES call_sessions (id) ON DELETE NO ACTION,
    CONSTRAINT call_participants_users_call_participants FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT call_participants_status_check CHECK (status IN ('joined', 'left'))
);

CREATE TABLE recordings (
    id UUID PRIMARY KEY,
    egress_id TEXT NULL,
    status TEXT NOT NULL,
    object_key TEXT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ NULL,
    duration_seconds BIGINT NULL,
    call_session_id UUID NOT NULL,
    started_by UUID NOT NULL,
    workspace_id UUID NOT NULL,
    CONSTRAINT recordings_call_sessions_recordings FOREIGN KEY (call_session_id) REFERENCES call_sessions (id) ON DELETE NO ACTION,
    CONSTRAINT recordings_users_started_recordings FOREIGN KEY (started_by) REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT recordings_workspaces_recordings FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION,
    CONSTRAINT recordings_status_check CHECK (status IN ('starting', 'active', 'completed', 'failed'))
);

CREATE UNIQUE INDEX recordings_egress_id_key ON recordings (egress_id);
