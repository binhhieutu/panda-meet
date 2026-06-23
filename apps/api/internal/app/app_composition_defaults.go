package app

func defaultRuntimeDeps(deps runtimeDeps) runtimeDeps {
	if deps.openDatabase == nil {
		deps.openDatabase = openEntDatabase
	}
	if deps.newAuthHandler == nil {
		deps.newAuthHandler = newAuthHTTPHandler
	}
	if deps.newAuthRPCHandler == nil {
		deps.newAuthRPCHandler = newAuthRPCHandler
	}
	if deps.newMemberRPCHandler == nil {
		deps.newMemberRPCHandler = newMemberRPCHandler
	}
	if deps.newRoomRPCHandler == nil {
		deps.newRoomRPCHandler = newRoomRPCHandler
	}
	if deps.newChatRPCHandler == nil {
		deps.newChatRPCHandler = newChatRPCHandler
	}
	if deps.newChatWSHandler == nil {
		deps.newChatWSHandler = newChatWSHandler
	}
	if deps.newCallRPCHandler == nil {
		deps.newCallRPCHandler = newCallRPCHandler
	}
	return deps
}
