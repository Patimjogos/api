package main

type Task struct {
	ID   uint   `gorm:"primaryKey"`
	Info string `gorm:"size: 255"`
}
