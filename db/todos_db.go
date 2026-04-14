package db

type TodoTable struct {
	Id          uint64
	IsCompleted bool
	TaskTitle   string
	UserId      uint64
}

var Todos []TodoTable
