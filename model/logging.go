package model

import "time"

type LogEventRequest struct {
	Event     string    `json:"event" binding:"required,min=3,max=100,printascii" validate:"required"`
	Data      string    `json:"data" binding:"required" validate:"required"`
	Timestamp time.Time `json:"timestamp" binding:"required" validate:"required"`
}

type LogEvent struct {
	ID        uint      `json:"-" gorm:"primaryKey"`
	UserID    uint      `json:"-"`
	Timestamp time.Time `json:"timestamp"`
	Event     string    `json:"event"`
	Data      string    `json:"data"`
}

func (db *DBConnector) StoreLogs(uid uint, events []LogEventRequest) error {
	eventsData := []LogEvent{}
	for _, v := range events {
		eventsData = append(eventsData, LogEvent{
			UserID:    uid,
			Timestamp: v.Timestamp,
			Event:     v.Event,
			Data:      v.Data,
		})
	}

	if err := db.DB.Create(eventsData).Error; err != nil {
		return err
	}

	return nil
}
