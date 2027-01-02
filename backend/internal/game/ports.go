package game

type RoomRepository interface {
	Save(room *Room) error
	FindByCode(code string) (*Room, error)
}
