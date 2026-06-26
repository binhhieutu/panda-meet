-- atlas:txmode none

CREATE INDEX CONCURRENTLY room_members_user_id_room_id ON room_members (user_id, room_id);
CREATE INDEX CONCURRENTLY rooms_workspace_id_created_at_id ON rooms (workspace_id, created_at, id);
