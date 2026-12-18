package boards_service

type boardEvent struct {
	BoardID string `json:"boardId"`
}

func (s *BoardsService) publishBoardEvent(boardID string, eventType string) {

	_ = s.eventBroadcaster.Publish(boardID, eventType, boardEvent{
		BoardID: boardID,
	})
}
