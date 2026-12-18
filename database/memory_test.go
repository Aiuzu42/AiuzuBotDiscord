package database

import (
	"strconv"
	"sync"
	"testing"

	"github.com/aiuzu42/AiuzuBotDiscord/models"
)

func TestMemoryConcurrentUpdates(t *testing.T) {
	m := &Memory{}
	for i := 0; i < 50; i++ {
		m.AddUser(models.User{UserID: strconv.Itoa(i)})
	}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if err := m.UpdateUser(id, []UpdateField{{Op: "$set", Key: "nickname", Value: "nick" + id}}); err != nil {
				t.Errorf("update %s: %s", id, err.Message)
			}
			m.IncreaseMessageCount(id, 1)
		}(strconv.Itoa(i))
	}
	wg.Wait()
	for i := 0; i < 50; i++ {
		id := strconv.Itoa(i)
		u, _ := m.GetUser(id, "")
		if u.Nickname != "nick"+id {
			t.Fatalf("user %s got nickname %q", id, u.Nickname)
		}
	}
}
