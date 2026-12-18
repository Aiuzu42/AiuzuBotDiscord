package database

import (
	"sync"
	"time"

	"github.com/aiuzu42/AiuzuBotDiscord/config"
	"github.com/aiuzu42/AiuzuBotDiscord/models"
)

type Memory struct {
	mu sync.Mutex
	db []models.User
}

func (m *Memory) InitDB(c config.DBConnection) *dBError {
	return nil
}

func (m *Memory) GetUser(userID string, username string) (models.User, *dBError) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.db {
		if (userID != "" && userID == u.UserID) || (username != "" && username == u.FullName) {
			return u, nil
		}
	}
	return models.User{}, &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) AddUser(user models.User) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.db {
		if user.UserID == u.UserID {
			return &dBError{Code: UserAlredyExistsCode, Message: UserAlredyExistsMessage}
		}
	}
	m.db = append(m.db, user)
	return nil
}

func (m *Memory) IncreaseMessageCount(userID string, xp int) (models.User, *dBError) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if userID == m.db[i].UserID {
			m.db[i].Server.MessageCount = m.db[i].Server.MessageCount + 1
			m.db[i].Vxp = m.db[i].Vxp + xp
			return m.db[i], nil
		}
	}
	return models.User{}, &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) AddJoinDate(userID string, date time.Time) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if userID == m.db[i].UserID {
			m.db[i].Server.AppendJoinDate(date)
			return nil
		}
	}
	return &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) AddLeaveDate(userID string, date time.Time) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if userID == m.db[i].UserID {
			m.db[i].Server.AppendLeftDates(date)
			return nil
		}
	}
	return &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) IncreaseSanction(userID string, reason string, mod string, modName string, command string) (models.User, *dBError) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if userID == m.db[i].UserID {
			m.db[i].Sanctions.Count = m.db[i].Sanctions.Count + 1
			details := models.Details{AdminID: mod, AdminName: modName, Command: command, Date: time.Now().Format(time.RFC822), Notes: reason}
			m.db[i].Sanctions.SanctionDetails = append(m.db[i].Sanctions.SanctionDetails, details)
			return m.db[i], nil
		}
	}
	return models.User{}, &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) UpdateUser(userID string, fields []UpdateField) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(fields) == 0 {
		return &dBError{Code: WrongParametersCode, Message: WrongParametersMessage}
	}
	for i := range m.db {
		if userID == m.db[i].UserID {
			for _, f := range fields {
				switch f.Key {
				case "nickname":
					m.db[i].Nickname = f.Value
				case "oldNicknames":
					m.db[i].OldNicknames = append(m.db[i].OldNicknames, f.Value)
				case "fullName":
					m.db[i].FullName = f.Value
				case "oldNames":
					m.db[i].OldNames = append(m.db[i].OldNames, f.Value)
				}
			}
			return nil
		}
	}
	return &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) ModifyVxp(userID string, vxp int) (int, *dBError) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if m.db[i].UserID == userID {
			m.db[i].Vxp = m.db[i].Vxp + vxp
			return m.db[i].Vxp, nil
		}
	}
	return 0, &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) SetVxp(userID string, vxp int) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if m.db[i].UserID == userID {
			m.db[i].Vxp = vxp
			return nil
		}
	}
	return &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}

func (m *Memory) ResetVxpDay(userID string, today int64) *dBError {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.db {
		if m.db[i].UserID == userID {
			m.db[i].VxpToday = 0
			m.db[i].DayVxp = today
			return nil
		}
	}
	return &dBError{Code: UserNotFoundCode, Message: UserNotFoundMessage}
}
